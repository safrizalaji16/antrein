// Package app administers internal accounts inside the actor's authority.
package app

import (
	"context"
	"slices"
	"strings"

	auditapp "github.com/safrizalaji16/antrein/backend/internal/audit/app"
	audit "github.com/safrizalaji16/antrein/backend/internal/audit/domain"
	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/clock"
	"github.com/safrizalaji16/antrein/backend/internal/platform/db"
	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
	"github.com/safrizalaji16/antrein/backend/internal/platform/ids"
	"github.com/safrizalaji16/antrein/backend/internal/platform/secure"
	users "github.com/safrizalaji16/antrein/backend/internal/users/domain"
)

// SessionRevoker ends sessions when authority changes.
type SessionRevoker interface {
	RevokeUser(ctx context.Context, actorID, userID string, reason audit.ReasonCode) error
}

type Service struct {
	Repo     users.Repository
	Tx       db.Transactor
	Audit    *auditapp.Service
	Sessions SessionRevoker
	Now      clock.Clock
}

// Input is the complete editable state of an account.
type Input struct {
	Name        string
	Login       string
	Role        string
	Status      string
	LocationIDs []string
	Password    string // required on create only
}

func (s *Service) List(ctx context.Context, actor auth.Principal) ([]users.User, error) {
	if err := actor.Require(auth.UsersManage, ""); err != nil {
		return nil, err
	}
	return s.Repo.List(ctx, actor.Scope())
}

func (s *Service) Roles(ctx context.Context, actor auth.Principal) ([]users.Role, error) {
	if err := actor.Require(auth.UsersManage, ""); err != nil {
		return nil, err
	}
	return s.Repo.Roles(ctx)
}

// manageable enforces that a scoped administrator can only touch officers and
// supervisors whose every location is inside the administrator's own scope.
func manageable(actor auth.Principal, user users.User) error {
	if actor.Global {
		return nil
	}
	if user.Role != auth.RoleOfficer && user.Role != auth.RoleSupervisor {
		return fault.ErrForbidden
	}
	for _, id := range user.LocationIDs {
		if !actor.InLocation(id) {
			return fault.ErrForbidden
		}
	}
	return nil
}

func (s *Service) resolve(ctx context.Context, input Input, user users.User) (users.User, error) {
	roles, err := s.Repo.Roles(ctx)
	if err != nil {
		return user, err
	}
	index := slices.IndexFunc(roles, func(role users.Role) bool { return role.Code == input.Role })
	if index < 0 {
		return user, fault.InvalidField("role", "Pilih peran yang tersedia.")
	}
	locations := slices.Clone(input.LocationIDs)
	slices.Sort(locations)
	user.Name, user.Login, user.Status = strings.TrimSpace(input.Name), auth.NormalizeLogin(input.Login), input.Status
	user.Role, user.RoleName, user.RoleID, user.GlobalScope = roles[index].Code, roles[index].Name, roles[index].ID, roles[index].GlobalScope
	user.LocationIDs = slices.Compact(locations)
	return user, user.Validate()
}

func snapshot(user users.User) map[string]any {
	return map[string]any{"status": user.Status, "role_id": user.RoleID, "location_ids": user.LocationIDs}
}

func (s *Service) Create(ctx context.Context, actor auth.Principal, input Input) (users.User, error) {
	if err := actor.Require(auth.UsersManage, ""); err != nil {
		return users.User{}, err
	}
	input.Status = users.Active
	user, err := s.resolve(ctx, input, users.User{ID: ids.New(), CreatedAt: s.Now()})
	if err != nil {
		return user, err
	}
	if err := manageable(actor, user); err != nil {
		return user, err
	}
	if problem := auth.ValidatePassword(input.Password, user.Login); problem != "" {
		return user, fault.InvalidField("password", problem)
	}
	hash := secure.HashPassword(input.Password)
	err = s.Tx.InTx(ctx, func(ctx context.Context) error {
		if err := s.Repo.Insert(ctx, user, hash); err != nil {
			return err
		}
		for _, locationID := range user.LocationIDs {
			if err := s.Repo.GrantLocation(ctx, user.ID, locationID); err != nil {
				return err
			}
		}
		return s.Audit.Record(ctx, auditapp.Entry{Action: audit.ActionUserCreated, Actor: auditapp.User(actor.UserID), EntityID: user.ID, After: snapshot(user)})
	})
	return user, err
}

func (s *Service) Update(ctx context.Context, actor auth.Principal, id string, input Input) (users.User, error) {
	if err := actor.Require(auth.UsersManage, ""); err != nil {
		return users.User{}, err
	}
	var updated users.User
	err := s.Tx.InTx(ctx, func(ctx context.Context) error {
		current, err := s.Repo.Lock(ctx, id)
		if err != nil {
			return err
		}
		if manageable(actor, current) != nil {
			return fault.ErrNotFound
		}
		if updated, err = s.resolve(ctx, input, current); err != nil {
			return err
		}
		if err := manageable(actor, updated); err != nil {
			return err
		}
		added, removed := users.Difference(updated.LocationIDs, current.LocationIDs), users.Difference(current.LocationIDs, updated.LocationIDs)
		roleChanged, statusChanged := updated.RoleID != current.RoleID, updated.Status != current.Status
		accessChanged := roleChanged || statusChanged || len(added)+len(removed) > 0
		if accessChanged && id == actor.UserID {
			return users.ErrSelfChange
		}
		if current.GlobalScope && current.Status == users.Active && (updated.Status != users.Active || !updated.GlobalScope) {
			others, err := s.Repo.OtherActiveAdmins(ctx, id)
			if err != nil {
				return err
			}
			if others == 0 {
				return users.ErrLastAdmin
			}
		}
		if accessChanged {
			busy, err := s.Repo.HasActiveCounterSession(ctx, id)
			if err != nil {
				return err
			}
			if busy {
				return users.ErrActiveSession
			}
		}
		if err := s.Repo.Update(ctx, updated, s.Now()); err != nil {
			return err
		}
		return s.recordUpdate(ctx, actor, current, updated, added, removed)
	})
	return updated, err
}

func (s *Service) recordUpdate(ctx context.Context, actor auth.Principal, current, updated users.User, added, removed []string) error {
	entry := auditapp.Entry{Actor: auditapp.User(actor.UserID), EntityID: updated.ID, Before: snapshot(current), After: snapshot(updated)}
	if current.Name != updated.Name || current.Login != updated.Login {
		entry.Action = audit.ActionUserUpdated
		if err := s.Audit.Record(ctx, entry); err != nil {
			return err
		}
	}
	if current.RoleID != updated.RoleID {
		entry.Action, entry.Reason = audit.ActionUserRoleChanged, string(audit.ReasonAccessAdministration)
		if err := s.Audit.Record(ctx, entry); err != nil {
			return err
		}
	}
	for index, locationID := range append(slices.Clone(added), removed...) {
		change := s.Repo.GrantLocation
		if index >= len(added) {
			change = s.Repo.RevokeLocation
		}
		if err := change(ctx, updated.ID, locationID); err != nil {
			return err
		}
		entry.Action, entry.LocationID, entry.Reason = audit.ActionUserLocationChanged, locationID, string(audit.ReasonAccessAdministration)
		if err := s.Audit.Record(ctx, entry); err != nil {
			return err
		}
	}
	entry.LocationID = ""
	reason := audit.ReasonAccessChanged
	if current.Status != updated.Status {
		entry.Action, entry.Reason = audit.ActionUserStatusChanged, string(audit.ReasonAccountAdministration)
		if err := s.Audit.Record(ctx, entry); err != nil {
			return err
		}
		if updated.Status == users.Inactive {
			reason = audit.ReasonAccountDeactivated
		}
	} else if current.RoleID == updated.RoleID && len(added)+len(removed) == 0 {
		return nil
	}
	return s.Sessions.RevokeUser(ctx, actor.UserID, updated.ID, reason)
}

// ResetPassword sets a new password and signs the user out everywhere.
func (s *Service) ResetPassword(ctx context.Context, actor auth.Principal, id, password string) error {
	if err := actor.Require(auth.UsersManage, ""); err != nil {
		return err
	}
	return s.Tx.InTx(ctx, func(ctx context.Context) error {
		user, err := s.Repo.Lock(ctx, id)
		if err != nil {
			return err
		}
		if manageable(actor, user) != nil {
			return fault.ErrNotFound
		}
		if problem := auth.ValidatePassword(password, user.Login); problem != "" {
			return fault.InvalidField("password", problem)
		}
		if err := s.Repo.SetPassword(ctx, id, secure.HashPassword(password), s.Now()); err != nil {
			return err
		}
		if err := s.Audit.Record(ctx, auditapp.Entry{Action: audit.ActionUserCredentialReset, Actor: auditapp.User(actor.UserID), EntityID: id, Reason: string(audit.ReasonAccountAdministration)}); err != nil {
			return err
		}
		return s.Sessions.RevokeUser(ctx, actor.UserID, id, audit.ReasonCredentialChanged)
	})
}
