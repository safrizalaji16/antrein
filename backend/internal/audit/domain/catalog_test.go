package audit

import (
	"errors"
	"testing"
)

func TestCatalogContainsEveryRequiredAction(t *testing.T) {
	t.Parallel()

	required := []Action{
		ActionAuthLoginSucceeded,
		ActionAuthLoginFailed,
		ActionAuthSessionRevoked,
		ActionQueueCheckInAssisted,
		ActionQueueCancelled,
		ActionQueueCalled,
		ActionQueueRecalled,
		ActionQueueSkipped,
		ActionQueueRestored,
		ActionQueueNoShow,
		ActionQueueReassigned,
		ActionQueuePriorityChanged,
		ActionQueueManuallyReordered,
		ActionQueueStatusOverridden,
		ActionQueueRegistered,
		ActionQueueCheckedIn,
		ActionQueueServingStarted,
		ActionQueueCompleted,
		ActionQueueExpired,
		ActionCounterSessionOpened,
		ActionCounterSessionClosed,
		ActionReportExported,
		ActionOutboxRedriven,
		ActionOrganizationUpdated,
		ActionLocationUpdated,
		ActionLocationStatusChanged,
		ActionServiceUpdated,
		ActionServiceStatusChanged,
		ActionCapacityUpdated,
		ActionScheduleUpdated,
		ActionHolidayUpdated,
		ActionCheckInPolicyUpdated,
		ActionLatenessPolicyUpdated,
		ActionCounterUpdated,
		ActionCounterServiceUpdated,
		ActionUserCreated,
		ActionUserStatusChanged,
		ActionUserLocationChanged,
		ActionRoleChanged,
		ActionPermissionChanged,
		ActionQueueDeadlineExtended,
		ActionQueueCapabilityRotated,
		ActionUserUpdated,
		ActionUserRoleChanged,
		ActionUserCredentialReset,
	}

	catalog := Catalog()
	if len(catalog) != len(required) {
		t.Fatalf("catalog has %d actions, want %d", len(catalog), len(required))
	}
	for _, action := range required {
		definition, ok := catalog[action]
		if !ok {
			t.Errorf("catalog is missing %q", action)
			continue
		}
		if definition.Entity == "" {
			t.Errorf("action %q has no entity", action)
		}
		if len(definition.AllowedActors) == 0 {
			t.Errorf("action %q has no allowed actor", action)
		}
		if !definition.RequireRequestID {
			t.Errorf("action %q must require request context", action)
		}
		if !definition.RequireEntityID {
			t.Errorf("action %q must require an entity identifier", action)
		}
	}
}

func TestReasonRequirementsAreExplicit(t *testing.T) {
	t.Parallel()

	requireReason := []Action{
		ActionAuthSessionRevoked,
		ActionQueueCheckInAssisted,
		ActionQueueSkipped,
		ActionQueueRestored,
		ActionQueueNoShow,
		ActionQueueReassigned,
		ActionQueuePriorityChanged,
		ActionQueueManuallyReordered,
		ActionQueueStatusOverridden,
		ActionQueueExpired,
		ActionReportExported,
		ActionOutboxRedriven,
		ActionLocationStatusChanged,
		ActionServiceStatusChanged,
		ActionCapacityUpdated,
		ActionScheduleUpdated,
		ActionHolidayUpdated,
		ActionCheckInPolicyUpdated,
		ActionLatenessPolicyUpdated,
		ActionUserStatusChanged,
		ActionUserLocationChanged,
		ActionRoleChanged,
		ActionPermissionChanged,
	}

	for _, action := range requireReason {
		definition, ok := DefinitionFor(action)
		if !ok {
			t.Fatalf("missing definition for %q", action)
		}
		if !definition.RequireReason {
			t.Errorf("action %q must require a reason", action)
		}
	}
}

func TestValidateContextRejectsMissingRequiredContext(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		action  Action
		context Context
		wantErr error
	}{
		{
			name:   "unknown action",
			action: Action("queue.unknown_action"),
			context: Context{
				ActorType: ActorUser,
				ActorID:   "0198a1b2-c3d4-7e5f-8a9b-c0d1e2f3a401",
				RequestID: "0198a1b2-c3d4-7e6f-9a9b-c0d1e2f3a406",
			},
			wantErr: ErrUnknownAction,
		},
		{
			name:   "user actor needs identity",
			action: ActionQueueCalled,
			context: Context{
				ActorType:  ActorUser,
				RequestID:  "0198a1b2-c3d4-7e6f-9a9b-c0d1e2f3a406",
				LocationID: "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404",
			},
			wantErr: ErrActorIDRequired,
		},
		{
			name:   "entity is mandatory",
			action: ActionQueueCalled,
			context: Context{
				ActorType:  ActorUser,
				ActorID:    "0198a1b2-c3d4-7e5f-8a9b-c0d1e2f3a401",
				RequestID:  "0198a1b2-c3d4-7e6f-9a9b-c0d1e2f3a406",
				LocationID: "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404",
			},
			wantErr: ErrEntityIDRequired,
		},
		{
			name:   "request is mandatory",
			action: ActionQueueCalled,
			context: Context{
				ActorType:  ActorUser,
				ActorID:    "0198a1b2-c3d4-7e5f-8a9b-c0d1e2f3a401",
				EntityID:   "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a403",
				LocationID: "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404",
			},
			wantErr: ErrRequestIDRequired,
		},
		{
			name:   "location scoped action needs location",
			action: ActionQueueCalled,
			context: Context{
				ActorType: ActorUser,
				ActorID:   "0198a1b2-c3d4-7e5f-8a9b-c0d1e2f3a401",
				EntityID:  "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a403",
				RequestID: "0198a1b2-c3d4-7e6f-9a9b-c0d1e2f3a406",
			},
			wantErr: ErrLocationIDRequired,
		},
		{
			name:   "intervention needs reason",
			action: ActionQueueSkipped,
			context: Context{
				ActorType:  ActorUser,
				ActorID:    "0198a1b2-c3d4-7e5f-8a9b-c0d1e2f3a401",
				EntityID:   "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a403",
				RequestID:  "0198a1b2-c3d4-7e6f-9a9b-c0d1e2f3a406",
				LocationID: "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404",
			},
			wantErr: ErrReasonRequired,
		},
		{
			name:   "system actor needs stable identity",
			action: ActionQueueNoShow,
			context: Context{
				ActorType:     ActorSystem,
				RequestID:     "0198a1b2-c3d4-7e7f-8a9b-c0d1e2f3a409",
				LocationID:    "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404",
				Reason:        "RESTORE_WINDOW_EXPIRED",
				PolicyVersion: "QUEUE_POLICY_V1",
			},
			wantErr: ErrSystemActorRequired,
		},
		{
			name:   "system actor needs policy version",
			action: ActionQueueNoShow,
			context: Context{
				ActorType:   ActorSystem,
				SystemActor: "queue-deadline-worker",
				RequestID:   "0198a1b2-c3d4-7e7f-8a9b-c0d1e2f3a409",
				LocationID:  "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404",
				Reason:      "RESTORE_WINDOW_EXPIRED",
			},
			wantErr: ErrPolicyVersionRequired,
		},
		{
			name:   "system actor cannot impersonate user",
			action: ActionQueueNoShow,
			context: Context{
				ActorType:     ActorSystem,
				ActorID:       "0198a1b2-c3d4-7e5f-8a9b-c0d1e2f3a401",
				SystemActor:   "queue-deadline-worker",
				RequestID:     "0198a1b2-c3d4-7e7f-8a9b-c0d1e2f3a409",
				LocationID:    "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404",
				Reason:        "RESTORE_WINDOW_EXPIRED",
				PolicyVersion: "QUEUE_POLICY_V1",
			},
			wantErr: ErrActorIDForbidden,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			err := ValidateContext(test.action, test.context)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("ValidateContext() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestValidateContextEnforcesExclusiveActorAttribution(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		action  Action
		context Context
		wantErr error
	}{
		{
			name:    "anonymous rejects actor ID",
			action:  ActionAuthLoginFailed,
			context: Context{ActorType: ActorAnonymous, ActorID: "0198a1b2-c3d4-7e5f-8a9b-c0d1e2f3a401", EntityID: "0198a1b2-c3d4-7e6f-8a9b-c0d1e2f3a405", RequestID: "0198a1b2-c3d4-7e6f-9a9b-c0d1e2f3a406"},
			wantErr: ErrActorIDForbidden,
		},
		{
			name:    "anonymous rejects system actor",
			action:  ActionAuthLoginFailed,
			context: Context{ActorType: ActorAnonymous, SystemActor: "auth-worker", EntityID: "0198a1b2-c3d4-7e6f-8a9b-c0d1e2f3a405", RequestID: "0198a1b2-c3d4-7e6f-9a9b-c0d1e2f3a406"},
			wantErr: ErrSystemActorForbidden,
		},
		{
			name:    "anonymous rejects policy version",
			action:  ActionAuthLoginFailed,
			context: Context{ActorType: ActorAnonymous, PolicyVersion: "AUTH_POLICY_V1", EntityID: "0198a1b2-c3d4-7e6f-8a9b-c0d1e2f3a405", RequestID: "0198a1b2-c3d4-7e6f-9a9b-c0d1e2f3a406"},
			wantErr: ErrPolicyVersionForbidden,
		},
		{
			name:    "user requires actor ID",
			action:  ActionAuthLoginFailed,
			context: Context{ActorType: ActorUser, EntityID: "0198a1b2-c3d4-7e6f-8a9b-c0d1e2f3a405", RequestID: "0198a1b2-c3d4-7e6f-9a9b-c0d1e2f3a406"},
			wantErr: ErrActorIDRequired,
		},
		{
			name:    "user rejects system actor",
			action:  ActionAuthLoginFailed,
			context: Context{ActorType: ActorUser, ActorID: "0198a1b2-c3d4-7e5f-8a9b-c0d1e2f3a401", SystemActor: "auth-worker", EntityID: "0198a1b2-c3d4-7e6f-8a9b-c0d1e2f3a405", RequestID: "0198a1b2-c3d4-7e6f-9a9b-c0d1e2f3a406"},
			wantErr: ErrSystemActorForbidden,
		},
		{
			name:    "user rejects policy version",
			action:  ActionAuthLoginFailed,
			context: Context{ActorType: ActorUser, ActorID: "0198a1b2-c3d4-7e5f-8a9b-c0d1e2f3a401", PolicyVersion: "AUTH_POLICY_V1", EntityID: "0198a1b2-c3d4-7e6f-8a9b-c0d1e2f3a405", RequestID: "0198a1b2-c3d4-7e6f-9a9b-c0d1e2f3a406"},
			wantErr: ErrPolicyVersionForbidden,
		},
		{
			name:    "customer requires actor ID",
			action:  ActionQueueCancelled,
			context: Context{ActorType: ActorCustomer, EntityID: "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a403", RequestID: "0198a1b2-c3d4-7e6f-9a9b-c0d1e2f3a406", LocationID: "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404", Reason: "CUSTOMER_REQUESTED"},
			wantErr: ErrActorIDRequired,
		},
		{
			name:    "customer rejects system actor",
			action:  ActionQueueCancelled,
			context: Context{ActorType: ActorCustomer, ActorID: "0198a1b2-c3d4-7e5f-9a9b-c0d1e2f3a402", SystemActor: "queue-worker", EntityID: "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a403", RequestID: "0198a1b2-c3d4-7e6f-9a9b-c0d1e2f3a406", LocationID: "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404", Reason: "CUSTOMER_REQUESTED"},
			wantErr: ErrSystemActorForbidden,
		},
		{
			name:    "customer rejects policy version",
			action:  ActionQueueCancelled,
			context: Context{ActorType: ActorCustomer, ActorID: "0198a1b2-c3d4-7e5f-9a9b-c0d1e2f3a402", PolicyVersion: "QUEUE_POLICY_V1", EntityID: "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a403", RequestID: "0198a1b2-c3d4-7e6f-9a9b-c0d1e2f3a406", LocationID: "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404", Reason: "CUSTOMER_REQUESTED"},
			wantErr: ErrPolicyVersionForbidden,
		},
		{
			name:    "system rejects actor ID",
			action:  ActionQueueNoShow,
			context: Context{ActorType: ActorSystem, ActorID: "0198a1b2-c3d4-7e5f-8a9b-c0d1e2f3a401", SystemActor: "queue-worker", EntityID: "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a403", RequestID: "0198a1b2-c3d4-7e7f-9a9b-c0d1e2f3a410", LocationID: "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404", Reason: "DEADLINE_EXPIRED", PolicyVersion: "QUEUE_POLICY_V1"},
			wantErr: ErrActorIDForbidden,
		},
		{
			name:    "system requires system actor",
			action:  ActionQueueNoShow,
			context: Context{ActorType: ActorSystem, EntityID: "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a403", RequestID: "0198a1b2-c3d4-7e7f-9a9b-c0d1e2f3a410", LocationID: "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404", Reason: "DEADLINE_EXPIRED", PolicyVersion: "QUEUE_POLICY_V1"},
			wantErr: ErrSystemActorRequired,
		},
		{
			name:    "system requires policy version",
			action:  ActionQueueNoShow,
			context: Context{ActorType: ActorSystem, SystemActor: "queue-deadline-worker", EntityID: "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a403", RequestID: "0198a1b2-c3d4-7e7f-9a9b-c0d1e2f3a410", LocationID: "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404", Reason: "DEADLINE_EXPIRED"},
			wantErr: ErrPolicyVersionRequired,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if err := ValidateContext(test.action, test.context); !errors.Is(err, test.wantErr) {
				t.Fatalf("ValidateContext() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestValidateContextAcceptsUserAnonymousAndSystemEvents(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		action  Action
		context Context
	}{
		{
			name:   "authenticated queue call",
			action: ActionQueueCalled,
			context: Context{
				ActorType:  ActorUser,
				ActorID:    "0198a1b2-c3d4-7e5f-8a9b-c0d1e2f3a401",
				EntityID:   "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a403",
				RequestID:  "0198a1b2-c3d4-7e6f-9a9b-c0d1e2f3a406",
				LocationID: "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404",
			},
		},
		{
			name:   "anonymous failed login",
			action: ActionAuthLoginFailed,
			context: Context{
				ActorType: ActorAnonymous,
				EntityID:  "0198a1b2-c3d4-7e6f-8a9b-c0d1e2f3a405",
				RequestID: "0198a1b2-c3d4-7e6f-aa9b-c0d1e2f3a407",
			},
		},
		{
			name:   "customer cancellation",
			action: ActionQueueCancelled,
			context: Context{
				ActorType:  ActorCustomer,
				ActorID:    "0198a1b2-c3d4-7e5f-9a9b-c0d1e2f3a402",
				EntityID:   "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a403",
				RequestID:  "0198a1b2-c3d4-7e6f-ba9b-c0d1e2f3a408",
				LocationID: "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404",
				Reason:     "CUSTOMER_REQUESTED",
			},
		},
		{
			name:   "scheduled no show",
			action: ActionQueueNoShow,
			context: Context{
				ActorType:     ActorSystem,
				SystemActor:   "queue-deadline-worker",
				EntityID:      "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a403",
				RequestID:     "0198a1b2-c3d4-7e7f-8a9b-c0d1e2f3a409",
				LocationID:    "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404",
				Reason:        "RESTORE_WINDOW_EXPIRED",
				PolicyVersion: "QUEUE_POLICY_V1",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if err := ValidateContext(test.action, test.context); err != nil {
				t.Fatalf("ValidateContext() error = %v", err)
			}
		})
	}
}

func TestValidateContextRejectsWhitespaceOnlyValues(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		context Context
		wantErr error
	}{
		{
			name: "actor ID",
			context: Context{
				ActorType:  ActorUser,
				ActorID:    "   ",
				RequestID:  "0198a1b2-c3d4-7e6f-9a9b-c0d1e2f3a406",
				LocationID: "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404",
			},
			wantErr: ErrActorIDRequired,
		},
		{
			name: "request ID",
			context: Context{
				ActorType:  ActorUser,
				ActorID:    "0198a1b2-c3d4-7e5f-8a9b-c0d1e2f3a401",
				EntityID:   "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a403",
				RequestID:  "	",
				LocationID: "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404",
			},
			wantErr: ErrRequestIDRequired,
		},
		{
			name: "reason",
			context: Context{
				ActorType:  ActorUser,
				ActorID:    "0198a1b2-c3d4-7e5f-8a9b-c0d1e2f3a401",
				EntityID:   "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a403",
				RequestID:  "0198a1b2-c3d4-7e6f-9a9b-c0d1e2f3a406",
				LocationID: "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404",
				Reason:     "\n",
			},
			wantErr: ErrReasonRequired,
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			err := ValidateContext(ActionQueueSkipped, test.context)
			if !errors.Is(err, test.wantErr) {
				t.Fatalf("ValidateContext() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestCatalogReturnsIndependentCopy(t *testing.T) {
	t.Parallel()

	catalog := Catalog()
	definition := catalog[ActionQueueCalled]
	definition.AllowedActors[0] = ActorSystem
	catalog[ActionQueueCalled] = definition
	delete(catalog, ActionQueueRecalled)

	canonical, ok := DefinitionFor(ActionQueueCalled)
	if !ok {
		t.Fatal("canonical catalog lost queue.called")
	}
	if canonical.AllowedActors[0] != ActorUser {
		t.Fatal("mutating Catalog actor slice changed canonical catalog")
	}
	if _, ok := DefinitionFor(ActionQueueRecalled); !ok {
		t.Fatal("deleting Catalog result changed canonical catalog")
	}
}

func TestValidateContextRejectsUnsafeAttributionValues(t *testing.T) {
	t.Parallel()

	valid := Context{
		ActorType:  ActorUser,
		ActorID:    "0198a1b2-c3d4-7e5f-8a9b-c0d1e2f3a401",
		EntityID:   "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a403",
		RequestID:  "0198a1b2-c3d4-7e6f-9a9b-c0d1e2f3a406",
		LocationID: "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404",
	}
	tests := []struct {
		name    string
		mutate  func(*Context)
		wantErr error
	}{
		{"actor ID", func(c *Context) { c.ActorID = "person@example.com" }, ErrActorIDInvalid},
		{"actor UUIDv4", func(c *Context) { c.ActorID = "0198a1b2-c3d4-4e5f-8a9b-c0d1e2f3a401" }, ErrActorIDInvalid},
		{"entity ID", func(c *Context) { c.EntityID = "ticket-access-token" }, ErrEntityIDInvalid},
		{"request ID", func(c *Context) { c.RequestID = "+628123456789" }, ErrRequestIDInvalid},
		{"location ID", func(c *Context) { c.LocationID = "location-1" }, ErrLocationIDInvalid},
		{"reason code", func(c *Context) { c.Reason = "OTP_SECRET" }, ErrReasonInvalid},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			context := valid
			test.mutate(&context)
			if err := ValidateContext(ActionQueueCalled, context); !errors.Is(err, test.wantErr) {
				t.Fatalf("ValidateContext() error = %v, want %v", err, test.wantErr)
			}
		})
	}
}

func TestValidateContextRejectsUnregisteredOrPIIBearingReasonCodes(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name    string
		action  Action
		context Context
	}{
		{
			name:   "PII-bearing customer name",
			action: ActionQueueCancelled,
			context: Context{
				ActorType: ActorCustomer, ActorID: "0198a1b2-c3d4-7e5f-9a9b-c0d1e2f3a402",
				EntityID: "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a403", RequestID: "0198a1b2-c3d4-7e6f-ba9b-c0d1e2f3a408",
				LocationID: "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404", Reason: "CUSTOMER_JANE_DOE",
			},
		},
		{
			name:   "syntactically valid but unregistered",
			action: ActionQueueSkipped,
			context: Context{
				ActorType: ActorUser, ActorID: "0198a1b2-c3d4-7e5f-8a9b-c0d1e2f3a401",
				EntityID: "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a403", RequestID: "0198a1b2-c3d4-7e6f-9a9b-c0d1e2f3a406",
				LocationID: "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404", Reason: "UNREGISTERED_REASON",
			},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if err := ValidateContext(test.action, test.context); !errors.Is(err, ErrReasonInvalid) {
				t.Fatalf("ValidateContext() error = %v, want %v", err, ErrReasonInvalid)
			}
		})
	}
}

func TestCanonicalReasonCodesCoverEveryRequiredActorAndAreDefensiveCopies(t *testing.T) {
	t.Parallel()

	for action, definition := range Catalog() {
		if !definition.RequireReason {
			continue
		}
		for _, actor := range definition.AllowedActors {
			if len(AllowedReasonCodes(action, actor)) == 0 {
				t.Errorf("action %q actor %q requires a reason without registered codes", action, actor)
			}
		}
	}
	if len(AllowedReasonCodes(ActionQueueCancelled, ActorUser)) == 0 {
		t.Fatal("staff cancellation requires registered reason codes")
	}

	codes := AllowedReasonCodes(ActionQueueSkipped, ActorUser)
	codes[0] = ReasonCode("MUTATED")
	fresh := AllowedReasonCodes(ActionQueueSkipped, ActorUser)
	if fresh[0] == ReasonCode("MUTATED") {
		t.Fatal("mutating AllowedReasonCodes result changed the canonical catalog")
	}
}

func TestValidateContextUsesActorSpecificReasonPolicy(t *testing.T) {
	t.Parallel()
	customer := Context{ActorType: ActorCustomer, ActorID: "0198a1b2-c3d4-7e5f-9a9b-c0d1e2f3a402", EntityID: "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a403", RequestID: "0198a1b2-c3d4-7e6f-9a9b-c0d1e2f3a406", LocationID: "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404"}
	if err := ValidateContext(ActionQueueCancelled, customer); err != nil {
		t.Fatalf("customer cancellation should not require a reason: %v", err)
	}
	staff := customer
	staff.ActorType = ActorUser
	staff.ActorID = "0198a1b2-c3d4-7e5f-8a9b-c0d1e2f3a401"
	if err := ValidateContext(ActionQueueCancelled, staff); !errors.Is(err, ErrReasonRequired) {
		t.Fatalf("staff cancellation error = %v, want %v", err, ErrReasonRequired)
	}
}

func TestValidateContextRejectsUnapprovedSystemAttribution(t *testing.T) {
	t.Parallel()
	valid := Context{ActorType: ActorSystem, SystemActor: "queue-deadline-worker", EntityID: "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a403", RequestID: "0198a1b2-c3d4-7e7f-8a9b-c0d1e2f3a409", LocationID: "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a404", Reason: "DEADLINE_EXPIRED", PolicyVersion: "QUEUE_POLICY_V1"}
	badActor := valid
	badActor.SystemActor = "person@example.com"
	if err := ValidateContext(ActionQueueNoShow, badActor); !errors.Is(err, ErrSystemActorInvalid) {
		t.Fatalf("system actor error = %v, want %v", err, ErrSystemActorInvalid)
	}
	badPolicy := valid
	badPolicy.PolicyVersion = "QUEUE_POLICY_V2"
	if err := ValidateContext(ActionQueueNoShow, badPolicy); !errors.Is(err, ErrPolicyVersionInvalid) {
		t.Fatalf("policy version error = %v, want %v", err, ErrPolicyVersionInvalid)
	}
}

func TestNetworkContextRelevanceIsExplicit(t *testing.T) {
	t.Parallel()
	for _, action := range []Action{ActionAuthLoginSucceeded, ActionAuthLoginFailed, ActionAuthSessionRevoked, ActionReportExported} {
		definition, _ := DefinitionFor(action)
		if !definition.NetworkContextRelevant {
			t.Errorf("action %q must declare network context relevance", action)
		}
	}
	definition, _ := DefinitionFor(ActionQueueCalled)
	if definition.NetworkContextRelevant {
		t.Fatal("routine queue call must not request network context")
	}
}

// QUEUE_POLICY_V1 names these codes verbatim; the catalog must accept them.
func TestReasonCodesCoverApprovedQueuePolicy(t *testing.T) {
	t.Parallel()
	for _, test := range []struct {
		action Action
		actor  ActorType
		reason ReasonCode
	}{
		{ActionQueueSkipped, ActorUser, "UNANSWERED_AFTER_THREE_CALLS"},
		{ActionQueueNoShow, ActorUser, "UNANSWERED_AFTER_RESTORE"},
		{ActionQueueNoShow, ActorSystem, "RESTORE_WINDOW_EXPIRED"},
		{ActionQueueNoShow, ActorSystem, "CHECK_IN_DEADLINE_PASSED"},
		{ActionQueueExpired, ActorSystem, "NO_CHECK_IN_OPPORTUNITY"},
	} {
		if !validReasonCode(test.action, test.actor, string(test.reason)) {
			t.Errorf("%s by %s rejects policy reason %s", test.action, test.actor, test.reason)
		}
	}
}
