/**
 * Hand-written DTOs for `api/openapi.yaml`. Go integration tests validate every
 * response against that contract, so these types follow the contract and not a
 * particular implementation.
 */

export type TicketStatus =
  | "BOOKED"
  | "CHECKED_IN"
  | "CALLED"
  | "SERVING"
  | "COMPLETED"
  | "SKIPPED"
  | "CANCELLED"
  | "NO_SHOW"
  | "EXPIRED";

export type RecordStatus = "ACTIVE" | "INACTIVE";
export type DateState = "OPEN" | "FULL" | "REGISTRATION_CLOSED" | "CLOSED";
export type EstimateFlag = "NO_ACTIVE_COUNTER" | "MAY_EXCEED_CLOSING";
export type Source = "ONLINE" | "WALK_IN";
export type FieldValue = string | number | boolean;

export type ServiceField = {
  key: string;
  label: string;
  type: "SELECT" | "NUMBER" | "BOOLEAN";
  required: boolean;
  options?: string[];
  min?: number;
  max?: number;
  purpose: string;
};

export type PublicLocation = {
  code: string;
  name: string;
  address: string;
  timezone: string;
  contact: string;
  arrivalInstructions: string;
};

export type OpeningHours = { weekday: number; startTime: string; endTime: string };

export type DateAvailability = {
  date: string;
  state: DateState;
  capacity: number;
  remaining: number;
  startAt: string | null;
  endAt: string | null;
  registrationClosesAt: string | null;
  note: string | null;
};

export type CatalogService = {
  id: string;
  code: string;
  name: string;
  description: string;
  requirements: string;
  expectedDurationMinutes: number;
  fields: ServiceField[];
  hours: OpeningHours[];
  dates: DateAvailability[];
  today: DateAvailability;
  wait: { ahead: number; minutes: number | null; activeCounters: number; flags: EstimateFlag[] };
};

export type Catalog = { location: PublicLocation; consentVersion: string; services: CatalogService[] };

export type BookingInput = {
  serviceId: string;
  visitDate: string;
  fullName: string;
  phone: string;
  fields: Record<string, FieldValue>;
  consent: boolean;
  consentVersion: string;
};

export type Alert = {
  id: string;
  kind: "NEAR_TURN_FIVE" | "NEAR_TURN_TWO" | "CALLED" | "SKIPPED" | "CANCELLED" | "COMPLETED";
  occurredAt: string;
  browserIntentId: string | null;
};

export type Ticket = {
  queueNumber: string;
  bookingCode: string;
  status: TicketStatus;
  statusReason: string | null;
  source: Source;
  visitDate: string;
  location: PublicLocation;
  service: { id: string; name: string; requirements: string; startAt: string; endAt: string };
  bookedAt: string;
  checkedInAt: string | null;
  servingAt: string | null;
  completedAt: string | null;
  endedAt: string | null;
  checkIn: {
    opensAt: string;
    deadlineAt: string;
    deadlineRevision: number;
    mechanisms: ("LOCATION_QR" | "STAFF_ASSISTED")[];
  };
  queue: {
    ahead: number;
    estimatedCallAt: string | null;
    activeCounters: number;
    flags: EstimateFlag[];
    current: { number: string; counterNumber: number; status: TicketStatus }[];
  } | null;
  call: {
    callId: string;
    callNumber: number;
    counterNumber: number;
    counterName: string;
    calledAt: string;
  } | null;
  restoreUntil: string | null;
  canCancel: boolean;
  alerts: { browserEnabled: boolean; recent: Alert[] };
  version: number;
};

export type IssuedTicket = { publicId: string; ticket: Ticket };

export type DisplayCall = {
  callId: string;
  number: string;
  counterNumber: number;
  counterName: string;
  status: TicketStatus;
  callNumber: number;
  calledAt: string;
};

export type Display = {
  location: { code: string; name: string; timezone: string };
  current: DisplayCall[];
  recent: DisplayCall[];
};

export type RoleCode = "OFFICER" | "SUPERVISOR" | "LOCATION_ADMIN" | "ADMIN";

export type Permission =
  | "locations.manage"
  | "services.manage"
  | "schedules.manage"
  | "schedules.override"
  | "counters.manage"
  | "counters.operate"
  | "queues.read"
  | "queues.create_walkin"
  | "queues.check_in"
  | "queues.call"
  | "queues.skip"
  | "queues.serve"
  | "queues.cancel"
  | "queues.no_show"
  | "queues.restore"
  | "queues.intervene"
  | "queues.reassign"
  | "queues.recover"
  | "operations.read"
  | "reports.read"
  | "reports.read_own"
  | "audit_logs.read"
  | "users.manage";

export type Session = {
  user: { id: string; name: string; login: string; role: RoleCode; roleName: string };
  permissions: Permission[];
  globalScope: boolean;
  locationIds: string[];
  expiresAt: string;
};

export type Location = PublicLocation & {
  id: string;
  allowMultiServiceTickets: boolean;
  displayRecentLimit: number;
  status: RecordStatus;
};

export type TicketAction =
  | "check-in"
  | "cancel"
  | "extend-deadline"
  | "serve"
  | "recall"
  | "skip"
  | "no-show"
  | "reassign"
  | "complete"
  | "restore"
  | "rotate-token";

export type StaffTicket = {
  id: string;
  queueNumber: string;
  bookingCode: string;
  customerAlias: string;
  maskedPhone: string;
  status: TicketStatus;
  statusReason: string | null;
  source: Source;
  locationId: string;
  serviceId: string;
  serviceName: string;
  visitDate: string;
  counter: { sessionId: string; number: number; name: string } | null;
  bookedAt: string;
  checkInOpensAt: string;
  checkInDeadlineAt: string;
  checkedInAt: string | null;
  lastCalledAt: string | null;
  servingAt: string | null;
  endedAt: string | null;
  durationSeconds: number | null;
  calls: { total: number; inCycle: number; limit: number; restored: boolean; nextRecallAt: string | null };
  restoreUntil: string | null;
  fields: Record<string, FieldValue>;
  internalNote: string | null;
  actions: TicketAction[];
  version: number;
};

export type HistoryEntry = {
  type: string;
  previousStatus: TicketStatus | null;
  newStatus: TicketStatus;
  actorType: "customer" | "user" | "system";
  actorName: string | null;
  reason: string | null;
  counterNumber: number | null;
  occurredAt: string;
};

export type StaffTicketDetail = StaffTicket & { history: HistoryEntry[] };
export type WalkInTicket = { publicId: string; ticket: StaffTicket };

export type Workspace = {
  session: {
    id: string;
    counterId: string;
    counterNumber: number;
    counterName: string;
    locationId: string;
    locationName: string;
    locationCode: string;
    timezone: string;
    serviceId: string | null;
    services: { id: string; name: string }[];
    openedAt: string;
  } | null;
  current: StaffTicket | null;
  ready: StaffTicket[];
  skipped: StaffTicket[];
  counts: { ready: number; booked: number };
  progress: { completed: number; averageSeconds: number };
};

export type OperationsService = {
  id: string;
  name: string;
  state: DateState;
  capacity: number;
  consumed: number;
  counts: Partial<Record<TicketStatus, number>>;
  activeCounters: number;
  estimatedMinutes: number | null;
  medianServiceMinutes: number | null;
  oldestWaitingSince: string | null;
  endAt: string | null;
  flags: EstimateFlag[];
};

export type OperationsCounter = {
  id: string;
  number: number;
  name: string;
  sessionId: string | null;
  officerName: string | null;
  openedAt: string | null;
  serviceIds: string[];
  ticket: StaffTicket | null;
};

export type Operations = {
  date: string;
  timezone: string;
  totals: Partial<Record<TicketStatus, number>>;
  services: OperationsService[];
  counters: OperationsCounter[];
  skipped: StaffTicket[];
};

export type CheckInChallenge = { challenge: string; expiresAt: string };

export type Service = {
  id: string;
  locationId: string;
  code: string;
  prefix: string;
  name: string;
  description: string;
  requirements: string;
  expectedDurationMinutes: number;
  dailyCapacity: number;
  bookingHorizonDays: number;
  registrationCutoffMinutes: number;
  checkInOpensBeforeMinutes: number;
  arrivalToleranceMinutes: number;
  fields: ServiceField[];
  status: RecordStatus;
  activeTickets: number;
};

export type ScheduleDay = { weekday: number; startTime: string; endTime: string; capacity?: number | null };
export type Schedule = { days: ScheduleDay[] };

export type HolidayKind = "CLOSED" | "REGISTRATION_CLOSED" | "OVERRIDE";

export type Holiday = {
  id: string;
  locationId: string;
  serviceId: string | null;
  serviceName: string | null;
  date: string;
  kind: HolidayKind;
  startTime: string | null;
  endTime: string | null;
  capacity: number | null;
  publicNote: string;
  createdByAdmin: boolean;
};

export type CounterSession = {
  id: string;
  counterId: string;
  counterNumber: number;
  counterName: string;
  locationId: string;
  officerName: string;
  serviceId: string | null;
  serviceIds: string[];
  openedAt: string;
  busy: boolean;
};

export type Counter = {
  id: string;
  locationId: string;
  number: number;
  name: string;
  status: RecordStatus;
  serviceIds: string[];
  session: CounterSession | null;
};

export type User = {
  id: string;
  name: string;
  login: string;
  role: RoleCode;
  roleName: string;
  status: RecordStatus;
  locationIds: string[];
  lastLoginAt: string | null;
  createdAt: string;
};

export type Role = { code: RoleCode; name: string; globalScope: boolean; permissions: Permission[] };

export type ReportMeasures = {
  created: number;
  online: number;
  walkIn: number;
  completed: number;
  cancelled: number;
  skipped: number;
  noShow: number;
  expired: number;
  averageWaitSeconds: number | null;
  medianWaitSeconds: number | null;
  averageServiceSeconds: number | null;
  medianServiceSeconds: number | null;
  medianEstimateErrorSeconds: number | null;
  capacity: number;
  consumed: number;
  utilization: number | null;
  noShowRate: number | null;
};

export type Report = {
  from: string;
  to: string;
  summary: ReportMeasures;
  days: (ReportMeasures & { date: string; locationName: string; serviceId: string; serviceName: string })[];
  services: (ReportMeasures & { id: string; name: string })[];
  locations: (ReportMeasures & { id: string; name: string })[];
  hours: { hour: number; registered: number; arrived: number }[];
  officers: {
    officerId: string;
    officerName: string;
    counterNumber: number;
    locationName: string;
    calls: number;
    completed: number;
    averageServiceSeconds: number | null;
    medianServiceSeconds: number | null;
  }[];
  archive: {
    date: string;
    locationName: string;
    serviceName: string;
    created: number | null;
    completed: number | null;
    cancelled: number | null;
    noShow: number | null;
    online: number | null;
    walkIn: number | null;
    averageWaitMinutes: number | null;
    averageServiceMinutes: number | null;
  }[];
};

export type AuditRecord = {
  id: string;
  action: string;
  entityType: string;
  entityId: string;
  actorType: "anonymous" | "customer" | "user" | "system";
  actorId?: string;
  actorName?: string;
  systemActor?: string;
  locationId?: string;
  reason?: string;
  before: Record<string, unknown> | null;
  after: Record<string, unknown> | null;
  requestId: string;
  ipAddress?: string;
  occurredAt: string;
};

export type Page<T> = { data: T[]; page: { nextCursor: string | null } };
