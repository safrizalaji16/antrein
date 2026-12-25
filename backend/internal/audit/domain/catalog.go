// Package audit defines the stable vocabulary and data-minimization rules
// used by audit writers. Persistence and transport integration are owned by
// later tasks.
package audit

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// Action is a stable machine-readable audit action code.
type Action string

const (
	ActionAuthLoginSucceeded     Action = "auth.login_succeeded"
	ActionAuthLoginFailed        Action = "auth.login_failed"
	ActionAuthSessionRevoked     Action = "auth.session_revoked"
	ActionQueueCheckInAssisted   Action = "queue.check_in_assisted"
	ActionQueueCancelled         Action = "queue.cancelled"
	ActionQueueCalled            Action = "queue.called"
	ActionQueueRecalled          Action = "queue.recalled"
	ActionQueueSkipped           Action = "queue.skipped"
	ActionQueueRestored          Action = "queue.restored"
	ActionQueueNoShow            Action = "queue.no_show"
	ActionQueueReassigned        Action = "queue.reassigned"
	ActionQueuePriorityChanged   Action = "queue.priority_changed"
	ActionQueueManuallyReordered Action = "queue.manually_reordered"
	ActionQueueStatusOverridden  Action = "queue.status_overridden"
	ActionQueueRegistered        Action = "queue.registered"
	ActionQueueCheckedIn         Action = "queue.checked_in"
	ActionQueueServingStarted    Action = "queue.serving_started"
	ActionQueueCompleted         Action = "queue.completed"
	ActionQueueExpired           Action = "queue.expired"
	ActionCounterSessionOpened   Action = "counter_session.opened"
	ActionCounterSessionClosed   Action = "counter_session.closed"
	ActionReportExported         Action = "report.exported"
	ActionOutboxRedriven         Action = "outbox.redriven"
	ActionOrganizationUpdated    Action = "organization.updated"
	ActionLocationUpdated        Action = "location.updated"
	ActionLocationStatusChanged  Action = "location.status_changed"
	ActionServiceUpdated         Action = "service.updated"
	ActionServiceStatusChanged   Action = "service.status_changed"
	ActionCapacityUpdated        Action = "capacity.updated"
	ActionScheduleUpdated        Action = "schedule.updated"
	ActionHolidayUpdated         Action = "holiday.updated"
	ActionCheckInPolicyUpdated   Action = "check_in_policy.updated"
	ActionLatenessPolicyUpdated  Action = "lateness_policy.updated"
	ActionCounterUpdated         Action = "counter.updated"
	ActionCounterServiceUpdated  Action = "counter_service.updated"
	ActionUserCreated            Action = "user.created"
	ActionUserStatusChanged      Action = "user.status_changed"
	ActionUserLocationChanged    Action = "user.location_changed"
	ActionRoleChanged            Action = "role.changed"
	ActionPermissionChanged      Action = "permission.changed"
	ActionQueueDeadlineExtended  Action = "queue.deadline_extended"
	ActionQueueCapabilityRotated Action = "queue.capability_rotated"
	ActionUserUpdated            Action = "user.updated"
	ActionUserRoleChanged        Action = "user.role_changed"
	ActionUserCredentialReset    Action = "user.credential_reset"
)

// EntityType identifies the kind of resource changed by an action.
type EntityType string

const (
	EntityAuthSession    EntityType = "auth_session"
	EntityQueueTicket    EntityType = "queue_ticket"
	EntityCounterSession EntityType = "counter_session"
	EntityReportExport   EntityType = "report_export"
	EntityOutboxEvent    EntityType = "outbox_event"
	EntityOrganization   EntityType = "organization"
	EntityLocation       EntityType = "location"
	EntityService        EntityType = "service"
	EntityCapacity       EntityType = "capacity"
	EntitySchedule       EntityType = "schedule"
	EntityHoliday        EntityType = "holiday"
	EntityCheckInPolicy  EntityType = "check_in_policy"
	EntityLatenessPolicy EntityType = "lateness_policy"
	EntityCounter        EntityType = "counter"
	EntityCounterService EntityType = "counter_service"
	EntityUser           EntityType = "user"
	EntityRole           EntityType = "role"
	EntityPermission     EntityType = "permission"
)

// ActorType distinguishes authenticated people, public ticket principals,
// anonymous requests, and named system jobs.
type ActorType string

const (
	ActorAnonymous ActorType = "anonymous"
	ActorCustomer  ActorType = "customer"
	ActorUser      ActorType = "user"
	ActorSystem    ActorType = "system"
)

// ReasonCode is a catalogued, non-free-text explanation for an intervention.
// Callers must not construct reason codes from customer or staff data.
type ReasonCode string

const (
	ReasonSessionSecurityResponse        ReasonCode = "SESSION_SECURITY_RESPONSE"
	ReasonAccountDeactivated             ReasonCode = "ACCOUNT_DEACTIVATED"
	ReasonCredentialChanged              ReasonCode = "CREDENTIAL_CHANGED"
	ReasonStaffAssistance                ReasonCode = "STAFF_ASSISTANCE"
	ReasonAccessibilityAssistance        ReasonCode = "ACCESSIBILITY_ASSISTANCE"
	ReasonCustomerRequested              ReasonCode = "CUSTOMER_REQUESTED"
	ReasonCustomerRequestConfirmed       ReasonCode = "CUSTOMER_REQUEST_CONFIRMED"
	ReasonDuplicateTicket                ReasonCode = "DUPLICATE_TICKET"
	ReasonPolicyViolation                ReasonCode = "POLICY_VIOLATION"
	ReasonCustomerTemporarilyUnavailable ReasonCode = "CUSTOMER_TEMPORARILY_UNAVAILABLE"
	ReasonOperationalFlow                ReasonCode = "OPERATIONAL_FLOW"
	ReasonCustomerReturned               ReasonCode = "CUSTOMER_RETURNED"
	ReasonSupervisorApproved             ReasonCode = "SUPERVISOR_APPROVED"
	ReasonCustomerAbsent                 ReasonCode = "CUSTOMER_ABSENT"
	ReasonRestoreWindowExpired           ReasonCode = "RESTORE_WINDOW_EXPIRED"
	ReasonCounterUnavailable             ReasonCode = "COUNTER_UNAVAILABLE"
	ReasonServiceRoutingCorrection       ReasonCode = "SERVICE_ROUTING_CORRECTION"
	ReasonApprovedPriorityAccommodation  ReasonCode = "APPROVED_PRIORITY_ACCOMMODATION"
	ReasonOperationalCorrection          ReasonCode = "OPERATIONAL_CORRECTION"
	ReasonBookingWindowExpired           ReasonCode = "BOOKING_WINDOW_EXPIRED"
	ReasonApprovedOperationalReport      ReasonCode = "APPROVED_OPERATIONAL_REPORT"
	ReasonApprovedRedrive                ReasonCode = "APPROVED_REDRIVE"
	ReasonApprovedConfigurationChange    ReasonCode = "APPROVED_CONFIGURATION_CHANGE"
	ReasonAccountAdministration          ReasonCode = "ACCOUNT_ADMINISTRATION"
	ReasonAccessAdministration           ReasonCode = "ACCESS_ADMINISTRATION"

	// Reason codes named by QUEUE_POLICY_V1.
	ReasonUnansweredAfterThreeCalls ReasonCode = "UNANSWERED_AFTER_THREE_CALLS"
	ReasonUnansweredAfterRestore    ReasonCode = "UNANSWERED_AFTER_RESTORE"
	ReasonCheckInDeadlinePassed     ReasonCode = "CHECK_IN_DEADLINE_PASSED"
	ReasonNoCheckInOpportunity      ReasonCode = "NO_CHECK_IN_OPPORTUNITY"
	ReasonCustomerDelayReported     ReasonCode = "CUSTOMER_DELAY_REPORTED"
	ReasonCustomerIdentityVerified  ReasonCode = "CUSTOMER_IDENTITY_VERIFIED"

	ReasonUserLogout         ReasonCode = "USER_LOGOUT"
	ReasonAccessChanged      ReasonCode = "ACCESS_CHANGED"
	ReasonPublicHoliday      ReasonCode = "PUBLIC_HOLIDAY"
	ReasonStaffShortage      ReasonCode = "STAFF_SHORTAGE"
	ReasonFacilityIssue      ReasonCode = "FACILITY_ISSUE"
	ReasonOperationalClosure ReasonCode = "OPERATIONAL_CLOSURE"
)

// Definition declares the context required before an audit record may be
// constructed for an action.
type Definition struct {
	Entity                 EntityType
	AllowedActors          []ActorType
	RequireEntityID        bool
	RequireRequestID       bool
	RequireLocationID      bool
	RequireReason          bool
	NetworkContextRelevant bool
}

// Context is the non-payload context validated for an audit event. ActorID is
// used only for customer/user actors; system jobs use SystemActor and must name
// the policy version they evaluated.
type Context struct {
	ActorType     ActorType
	ActorID       string
	SystemActor   string
	EntityID      string
	RequestID     string
	LocationID    string
	Reason        string
	PolicyVersion string
}

var (
	ErrUnknownAction          = errors.New("unknown audit action")
	ErrActorNotAllowed        = errors.New("actor type is not allowed")
	ErrActorIDRequired        = errors.New("actor ID is required")
	ErrActorIDInvalid         = errors.New("actor ID must be a UUIDv7")
	ErrActorIDForbidden       = errors.New("actor ID is forbidden for this actor type")
	ErrSystemActorRequired    = errors.New("system actor is required")
	ErrSystemActorForbidden   = errors.New("system actor is forbidden for this actor type")
	ErrPolicyVersionForbidden = errors.New("policy version is forbidden for this actor type")
	ErrEntityIDRequired       = errors.New("entity ID is required")
	ErrEntityIDInvalid        = errors.New("entity ID must be a UUIDv7")
	ErrRequestIDRequired      = errors.New("request ID is required")
	ErrRequestIDInvalid       = errors.New("request ID must be a UUIDv7")
	ErrLocationIDRequired     = errors.New("location ID is required")
	ErrLocationIDInvalid      = errors.New("location ID must be a UUIDv7")
	ErrReasonRequired         = errors.New("reason is required")
	ErrReasonInvalid          = errors.New("reason must be a stable non-sensitive code")
	ErrPolicyVersionRequired  = errors.New("policy version is required for a system actor")
	ErrPolicyVersionInvalid   = errors.New("policy version is not approved for this action")
	ErrSystemActorInvalid     = errors.New("system actor is not approved for this action")
)

var uuidV7ContextPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)

func define(entity EntityType, location, reason bool, actors ...ActorType) Definition {
	return Definition{
		Entity:            entity,
		AllowedActors:     actors,
		RequireEntityID:   true,
		RequireRequestID:  true,
		RequireLocationID: location,
		RequireReason:     reason,
	}
}

func defineNetwork(entity EntityType, location, reason bool, actors ...ActorType) Definition {
	definition := define(entity, location, reason, actors...)
	definition.NetworkContextRelevant = true
	return definition
}

var definitions = map[Action]Definition{
	ActionAuthLoginSucceeded:     defineNetwork(EntityAuthSession, false, false, ActorUser),
	ActionAuthLoginFailed:        defineNetwork(EntityAuthSession, false, false, ActorAnonymous, ActorUser),
	ActionAuthSessionRevoked:     defineNetwork(EntityAuthSession, false, true, ActorUser),
	ActionQueueCheckInAssisted:   define(EntityQueueTicket, true, true, ActorUser),
	ActionQueueCancelled:         define(EntityQueueTicket, true, false, ActorCustomer, ActorUser),
	ActionQueueCalled:            define(EntityQueueTicket, true, false, ActorUser),
	ActionQueueRecalled:          define(EntityQueueTicket, true, false, ActorUser),
	ActionQueueSkipped:           define(EntityQueueTicket, true, true, ActorUser),
	ActionQueueRestored:          define(EntityQueueTicket, true, true, ActorUser),
	ActionQueueNoShow:            define(EntityQueueTicket, true, true, ActorUser, ActorSystem),
	ActionQueueReassigned:        define(EntityQueueTicket, true, true, ActorUser),
	ActionQueuePriorityChanged:   define(EntityQueueTicket, true, true, ActorUser),
	ActionQueueManuallyReordered: define(EntityQueueTicket, true, true, ActorUser),
	ActionQueueStatusOverridden:  define(EntityQueueTicket, true, true, ActorUser),
	ActionQueueRegistered:        define(EntityQueueTicket, true, false, ActorCustomer, ActorUser),
	ActionQueueCheckedIn:         define(EntityQueueTicket, true, false, ActorCustomer, ActorUser),
	ActionQueueServingStarted:    define(EntityQueueTicket, true, false, ActorUser),
	ActionQueueCompleted:         define(EntityQueueTicket, true, false, ActorUser),
	ActionQueueExpired:           define(EntityQueueTicket, true, true, ActorSystem),
	ActionCounterSessionOpened:   define(EntityCounterSession, true, false, ActorUser),
	ActionCounterSessionClosed:   define(EntityCounterSession, true, false, ActorUser),
	ActionReportExported:         defineNetwork(EntityReportExport, false, true, ActorUser),
	ActionOutboxRedriven:         define(EntityOutboxEvent, false, true, ActorUser),
	ActionOrganizationUpdated:    define(EntityOrganization, false, false, ActorUser),
	ActionLocationUpdated:        define(EntityLocation, true, false, ActorUser),
	ActionLocationStatusChanged:  define(EntityLocation, true, true, ActorUser),
	ActionServiceUpdated:         define(EntityService, true, false, ActorUser),
	ActionServiceStatusChanged:   define(EntityService, true, true, ActorUser),
	ActionCapacityUpdated:        define(EntityCapacity, true, true, ActorUser),
	ActionScheduleUpdated:        define(EntitySchedule, true, true, ActorUser),
	ActionHolidayUpdated:         define(EntityHoliday, true, true, ActorUser),
	ActionCheckInPolicyUpdated:   define(EntityCheckInPolicy, true, true, ActorUser),
	ActionLatenessPolicyUpdated:  define(EntityLatenessPolicy, true, true, ActorUser),
	ActionCounterUpdated:         define(EntityCounter, true, false, ActorUser),
	ActionCounterServiceUpdated:  define(EntityCounterService, true, false, ActorUser),
	ActionUserCreated:            define(EntityUser, false, false, ActorUser),
	ActionUserStatusChanged:      define(EntityUser, false, true, ActorUser),
	ActionUserLocationChanged:    define(EntityUser, true, true, ActorUser),
	ActionRoleChanged:            define(EntityRole, false, true, ActorUser),
	ActionPermissionChanged:      define(EntityPermission, false, true, ActorUser),
	ActionQueueDeadlineExtended:  define(EntityQueueTicket, true, true, ActorUser),
	ActionQueueCapabilityRotated: define(EntityQueueTicket, true, true, ActorUser),
	ActionUserUpdated:            define(EntityUser, false, false, ActorUser),
	ActionUserRoleChanged:        define(EntityUser, false, true, ActorUser),
	ActionUserCredentialReset:    define(EntityUser, false, true, ActorUser),
}

var reasonCodes = map[Action]map[ActorType][]ReasonCode{
	ActionAuthSessionRevoked:     {ActorUser: {ReasonSessionSecurityResponse, ReasonAccountDeactivated, ReasonCredentialChanged, ReasonUserLogout, ReasonAccessChanged}},
	ActionQueueCheckInAssisted:   {ActorUser: {ReasonStaffAssistance, ReasonAccessibilityAssistance}},
	ActionQueueCancelled:         {ActorCustomer: {ReasonCustomerRequested}, ActorUser: {ReasonCustomerRequestConfirmed, ReasonDuplicateTicket, ReasonPolicyViolation}},
	ActionQueueSkipped:           {ActorUser: {ReasonUnansweredAfterThreeCalls, ReasonCustomerTemporarilyUnavailable, ReasonOperationalFlow}},
	ActionQueueRestored:          {ActorUser: {ReasonCustomerReturned, ReasonSupervisorApproved}},
	ActionQueueNoShow:            {ActorUser: {ReasonUnansweredAfterRestore, ReasonCustomerAbsent, ReasonRestoreWindowExpired}, ActorSystem: {ReasonRestoreWindowExpired, ReasonCheckInDeadlinePassed}},
	ActionQueueReassigned:        {ActorUser: {ReasonCounterUnavailable, ReasonServiceRoutingCorrection}},
	ActionQueuePriorityChanged:   {ActorUser: {ReasonApprovedPriorityAccommodation, ReasonOperationalCorrection}},
	ActionQueueManuallyReordered: {ActorUser: {ReasonOperationalCorrection}},
	ActionQueueStatusOverridden:  {ActorUser: {ReasonOperationalCorrection}},
	ActionQueueExpired:           {ActorSystem: {ReasonBookingWindowExpired, ReasonRestoreWindowExpired, ReasonNoCheckInOpportunity}},
	ActionReportExported:         {ActorUser: {ReasonApprovedOperationalReport}},
	ActionOutboxRedriven:         {ActorUser: {ReasonApprovedRedrive}},
	ActionLocationStatusChanged:  {ActorUser: {ReasonApprovedConfigurationChange}},
	ActionServiceStatusChanged:   {ActorUser: {ReasonApprovedConfigurationChange}},
	ActionCapacityUpdated:        {ActorUser: {ReasonApprovedConfigurationChange}},
	ActionScheduleUpdated:        {ActorUser: {ReasonApprovedConfigurationChange}},
	ActionHolidayUpdated:         {ActorUser: {ReasonApprovedConfigurationChange, ReasonPublicHoliday, ReasonStaffShortage, ReasonFacilityIssue, ReasonOperationalClosure}},
	ActionCheckInPolicyUpdated:   {ActorUser: {ReasonApprovedConfigurationChange}},
	ActionLatenessPolicyUpdated:  {ActorUser: {ReasonApprovedConfigurationChange}},
	ActionUserStatusChanged:      {ActorUser: {ReasonAccountAdministration}},
	ActionUserLocationChanged:    {ActorUser: {ReasonAccessAdministration}},
	ActionRoleChanged:            {ActorUser: {ReasonAccessAdministration}},
	ActionPermissionChanged:      {ActorUser: {ReasonAccessAdministration}},
	ActionQueueDeadlineExtended:  {ActorUser: {ReasonCustomerDelayReported, ReasonAccessibilityAssistance, ReasonOperationalFlow}},
	ActionQueueCapabilityRotated: {ActorUser: {ReasonCustomerIdentityVerified, ReasonSessionSecurityResponse}},
	ActionUserRoleChanged:        {ActorUser: {ReasonAccessAdministration}},
	ActionUserCredentialReset:    {ActorUser: {ReasonAccountAdministration}},
}

// AllowedReasonCodes returns an independent copy of the canonical reason-code
// allowlist for one action and actor type.
func AllowedReasonCodes(action Action, actor ActorType) []ReasonCode {
	return append([]ReasonCode(nil), reasonCodes[action][actor]...)
}

// Catalog returns an independent copy of the canonical action catalog.
func Catalog() map[Action]Definition {
	catalog := make(map[Action]Definition, len(definitions))
	for action, definition := range definitions {
		definition.AllowedActors = append([]ActorType(nil), definition.AllowedActors...)
		catalog[action] = definition
	}
	return catalog
}

// DefinitionFor returns a copied definition for a canonical action.
func DefinitionFor(action Action) (Definition, bool) {
	definition, ok := definitions[action]
	if !ok {
		return Definition{}, false
	}
	definition.AllowedActors = append([]ActorType(nil), definition.AllowedActors...)
	return definition, true
}

// ValidateContext rejects incomplete or actor-incompatible audit context.
func ValidateContext(action Action, context Context) error {
	definition, ok := definitions[action]
	if !ok {
		return fmt.Errorf("%w: %q", ErrUnknownAction, action)
	}
	if !actorAllowed(definition.AllowedActors, context.ActorType) {
		return fmt.Errorf("%w: %q for %q", ErrActorNotAllowed, context.ActorType, action)
	}

	switch context.ActorType {
	case ActorAnonymous:
		if !blank(context.ActorID) {
			return ErrActorIDForbidden
		}
		if !blank(context.SystemActor) {
			return ErrSystemActorForbidden
		}
		if !blank(context.PolicyVersion) {
			return ErrPolicyVersionForbidden
		}
	case ActorUser, ActorCustomer:
		if blank(context.ActorID) {
			return ErrActorIDRequired
		}
		if !validUUIDv7(context.ActorID) {
			return ErrActorIDInvalid
		}
		if !blank(context.SystemActor) {
			return ErrSystemActorForbidden
		}
		if !blank(context.PolicyVersion) {
			return ErrPolicyVersionForbidden
		}
	case ActorSystem:
		if !blank(context.ActorID) {
			return ErrActorIDForbidden
		}
		if blank(context.SystemActor) {
			return ErrSystemActorRequired
		}
		if context.SystemActor != "queue-deadline-worker" || (action != ActionQueueNoShow && action != ActionQueueExpired) {
			return ErrSystemActorInvalid
		}
		if blank(context.PolicyVersion) {
			return ErrPolicyVersionRequired
		}
		if context.PolicyVersion != "QUEUE_POLICY_V1" {
			return ErrPolicyVersionInvalid
		}
	}

	if definition.RequireEntityID && blank(context.EntityID) {
		return ErrEntityIDRequired
	}
	if !blank(context.EntityID) && !validUUIDv7(context.EntityID) {
		return ErrEntityIDInvalid
	}
	if definition.RequireRequestID && blank(context.RequestID) {
		return ErrRequestIDRequired
	}
	if !blank(context.RequestID) && !validUUIDv7(context.RequestID) {
		return ErrRequestIDInvalid
	}
	if definition.RequireLocationID && blank(context.LocationID) {
		return ErrLocationIDRequired
	}
	if !blank(context.LocationID) && !validUUIDv7(context.LocationID) {
		return ErrLocationIDInvalid
	}
	reasonRequired := definition.RequireReason || (action == ActionQueueCancelled && context.ActorType == ActorUser)
	if reasonRequired && blank(context.Reason) {
		return ErrReasonRequired
	}
	if !blank(context.Reason) && !validReasonCode(action, context.ActorType, context.Reason) {
		return ErrReasonInvalid
	}
	return nil
}

func validUUIDv7(value string) bool {
	return uuidV7ContextPattern.MatchString(value)
}

func validReasonCode(action Action, actor ActorType, value string) bool {
	for _, allowed := range reasonCodes[action][actor] {
		if value == string(allowed) {
			return true
		}
	}
	return false
}

func blank(value string) bool {
	return strings.TrimSpace(value) == ""
}

func actorAllowed(allowed []ActorType, actor ActorType) bool {
	for _, candidate := range allowed {
		if candidate == actor {
			return true
		}
	}
	return false
}
