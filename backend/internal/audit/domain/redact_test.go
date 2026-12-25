package audit

import (
	"reflect"
	"testing"
	"time"
)

func TestRedactUsesDenyByDefaultEntityAllowlist(t *testing.T) {
	t.Parallel()

	input := map[string]any{
		"status":              "CHECKED_IN",
		"previous_status":     "BOOKED",
		"service_id":          "0198a1b2-c3d4-7e5f-8a9b-c0d1e2f3a4b5",
		"location_id":         "0198a1b2-c3d4-7e5f-9a9b-c0d1e2f3a4b6",
		"capacity_released":   false,
		"phone":               "+628123456789",
		"customer_name":       "Sensitive Customer",
		"password_hash":       "hash",
		"ticket_access_token": "secret-token",
		"proof":               "signed-proof",
		"internal_note":       "private staff note",
		"additional_fields": map[string]any{
			"medical_condition": "sensitive",
		},
		"unknown_safe_looking_field": "must still be denied",
	}

	got := Redact(EntityQueueTicket, input)
	want := map[string]any{
		"status":            "CHECKED_IN",
		"previous_status":   "BOOKED",
		"service_id":        "0198a1b2-c3d4-7e5f-8a9b-c0d1e2f3a4b5",
		"location_id":       "0198a1b2-c3d4-7e5f-9a9b-c0d1e2f3a4b6",
		"capacity_released": false,
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Redact() = %#v, want %#v", got, want)
	}
}

func TestRedactRejectsUnsafeValuesInAllowedFields(t *testing.T) {
	t.Parallel()

	tests := []struct {
		name   string
		entity EntityType
		key    string
		value  any
	}{
		{name: "PII in status", entity: EntityQueueTicket, key: "status", value: "customer@example.com"},
		{name: "secret in error code", entity: EntityOutboxEvent, key: "last_error_code", value: "sk-live-super-secret"},
		{name: "phone in role status", entity: EntityRole, key: "status", value: "+628123456789"},
		{name: "email in permission code", entity: EntityPermission, key: "code", value: "person@example.com"},
		{name: "token in service ID", entity: EntityQueueTicket, key: "service_id", value: "service-sk_live_super_secret"},
		{name: "name in location ID", entity: EntityQueueTicket, key: "location_id", value: "location-JaneDoe"},
		{name: "free text in event type", entity: EntityOutboxEvent, key: "event_type", value: "Customer Jane Doe failed"},
		{name: "string timestamp", entity: EntityAuthSession, key: "revoked_at", value: "jane@example.com"},
		{name: "negative count", entity: EntityOutboxEvent, key: "attempt_count", value: -1},
		{name: "invalid timezone", entity: EntityLocation, key: "timezone", value: "customer@example.com"},
		{name: "invalid location list member", entity: EntityUser, key: "location_ids", value: []string{"0198a1b2-c3d4-7e5f-9a9b-c0d1e2f3a4b6", "jane@example.com"}},
		{name: "unnecessary role name removed", entity: EntityRole, key: "name", value: "Jane Doe"},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := Redact(test.entity, map[string]any{test.key: test.value}); len(got) != 0 {
				t.Fatalf("Redact() retained unsafe allowed value: %#v", got)
			}
		})
	}
}

func TestRedactAcceptsOnlyDocumentedSafeValueShapes(t *testing.T) {
	t.Parallel()

	timestamp := time.Date(2026, time.August, 3, 10, 30, 0, 0, time.UTC)
	tests := []struct {
		name   string
		entity EntityType
		input  map[string]any
	}{
		{
			name:   "queue ticket",
			entity: EntityQueueTicket,
			input:  map[string]any{"status": "CHECKED_IN", "source": "ONLINE", "service_id": "0198a1b2-c3d4-7e5f-8a9b-c0d1e2f3a4b5", "location_id": "0198a1b2-c3d4-7e5f-9a9b-c0d1e2f3a4b6", "counter_id": "0198a1b2-c3d4-7e5f-ba9b-c0d1e2f3a4b8", "capacity_released": false, "policy_version": "QUEUE_POLICY_V1", "call_number": 2, "restore_cycle": 1},
		},
		{
			name:   "auth session",
			entity: EntityAuthSession,
			input:  map[string]any{"outcome": "FAILED", "session_status": "REVOKED", "revoked_at": timestamp},
		},
		{
			name:   "configuration",
			entity: EntitySchedule,
			input:  map[string]any{"service_id": "0198a1b2-c3d4-7e5f-8a9b-c0d1e2f3a4b5", "location_id": "0198a1b2-c3d4-7e5f-9a9b-c0d1e2f3a4b6", "day_of_week": "MONDAY", "start_time": "08:00", "end_time": "17:00", "status": "ACTIVE"},
		},
		{
			name:   "user location IDs",
			entity: EntityUser,
			input:  map[string]any{"status": "ACTIVE", "role_id": "0198a1b2-c3d4-7e6f-8a9b-c0d1e2f3a4b9", "location_ids": []string{"0198a1b2-c3d4-7e5f-9a9b-c0d1e2f3a4b6", "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a4b7"}},
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			t.Parallel()
			if got := Redact(test.entity, test.input); !reflect.DeepEqual(got, test.input) {
				t.Fatalf("Redact() = %#v, want %#v", got, test.input)
			}
		})
	}
}

func TestEveryAllowedFieldRejectsRepresentativePIIAndSecrets(t *testing.T) {
	t.Parallel()

	unsafeValues := []any{
		"jane.doe@example.com",
		"+628123456789",
		"sk_live_super_secret",
		"ABCDEF123456",
		"service-1",
		"0198a1b2-c3d4-4e5f-8a9b-c0d1e2f3a4b5",
		123456,
		81234567,
		628123456789,
	}
	seen := make(map[EntityType]struct{})
	for _, definition := range Catalog() {
		if _, ok := seen[definition.Entity]; ok {
			continue
		}
		seen[definition.Entity] = struct{}{}
		for _, field := range AllowedFields(definition.Entity) {
			for _, unsafe := range unsafeValues {
				got := Redact(definition.Entity, map[string]any{field: unsafe})
				if len(got) != 0 {
					t.Errorf("entity %q field %q retained unsafe value %#v: %#v", definition.Entity, field, unsafe, got)
				}
			}
		}
	}
}

func TestRedactHardDeniesSensitiveKeysRegardlessOfCase(t *testing.T) {
	t.Parallel()

	input := map[string]any{
		"status":          "ACTIVE",
		"Password":        "secret",
		"SESSION-TOKEN":   "secret",
		"apiKey":          "secret",
		"OTP":             "123456",
		"Phone_Number":    "+628123456789",
		"InternalNote":    "private",
		"OnSiteProof":     "proof",
		"credential_hash": "hash",
	}

	got := Redact(EntityUser, input)
	want := map[string]any{"status": "ACTIVE"}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Redact() = %#v, want %#v", got, want)
	}
}

func TestRedactRejectsComplexValuesUnlessExplicitlySupported(t *testing.T) {
	t.Parallel()

	input := map[string]any{
		"status":       map[string]any{"value": "ACTIVE", "token": "secret"},
		"location_ids": []string{"0198a1b2-c3d4-7e5f-9a9b-c0d1e2f3a4b6", "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a4b7"},
	}

	got := Redact(EntityUser, input)
	want := map[string]any{"location_ids": []string{"0198a1b2-c3d4-7e5f-9a9b-c0d1e2f3a4b6", "0198a1b2-c3d4-7e5f-aa9b-c0d1e2f3a4b7"}}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("Redact() = %#v, want %#v", got, want)
	}

	input["location_ids"].([]string)[0] = "changed"
	if got["location_ids"].([]string)[0] != "0198a1b2-c3d4-7e5f-9a9b-c0d1e2f3a4b6" {
		t.Fatal("Redact() retained caller-owned slice")
	}
}

func TestRedactDoesNotMutateInput(t *testing.T) {
	t.Parallel()

	input := map[string]any{
		"status": "ACTIVE",
		"phone":  "+628123456789",
	}
	before := map[string]any{
		"status": "ACTIVE",
		"phone":  "+628123456789",
	}

	_ = Redact(EntityUser, input)
	if !reflect.DeepEqual(input, before) {
		t.Fatalf("Redact() mutated input: %#v", input)
	}
}

func TestEveryCatalogEntityHasAFieldPolicy(t *testing.T) {
	t.Parallel()

	for action, definition := range Catalog() {
		fields := AllowedFields(definition.Entity)
		if len(fields) == 0 {
			t.Errorf("action %q entity %q has no redaction allowlist", action, definition.Entity)
		}
	}
}

func TestAllowedFieldsReturnsIndependentSortedCopy(t *testing.T) {
	t.Parallel()

	first := AllowedFields(EntityQueueTicket)
	second := AllowedFields(EntityQueueTicket)
	if len(first) == 0 {
		t.Fatal("queue-ticket allowlist is empty")
	}
	first[0] = "phone"
	if reflect.DeepEqual(first, second) {
		t.Fatal("AllowedFields() returned caller-shared storage")
	}
	for index := 1; index < len(second); index++ {
		if second[index-1] > second[index] {
			t.Fatalf("AllowedFields() is not sorted: %#v", second)
		}
	}
}

func TestUnknownEntityRedactsEverything(t *testing.T) {
	t.Parallel()

	got := Redact(EntityType("credential"), map[string]any{
		"status": "ACTIVE",
		"token":  "secret",
	})
	if len(got) != 0 {
		t.Fatalf("unknown entity retained fields: %#v", got)
	}
}
