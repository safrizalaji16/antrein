package audit

import (
	"encoding/json"
	"math"
	"regexp"
	"sort"
	"strings"
	"time"
	"unicode"
)

type fieldValidator func(any) (any, bool)

var (
	queuePrefixPattern = regexp.MustCompile(`^[A-Z][A-Z0-9]{0,9}$`)
	clockPattern       = regexp.MustCompile(`^(?:[01][0-9]|2[0-3]):[0-5][0-9]$`)
	uuidV7Pattern      = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-7[0-9a-f]{3}-[89ab][0-9a-f]{3}-[0-9a-f]{12}$`)
)

var fieldPolicies = map[EntityType]map[string]fieldValidator{
	EntityAuthSession: {
		"outcome":        enumString("SUCCEEDED", "FAILED"),
		"session_status": enumString("ACTIVE", "REVOKED", "EXPIRED"),
		"revoked_at":     utcTimestamp,
	},
	EntityQueueTicket: {
		"status":            queueStatus,
		"previous_status":   queueStatus,
		"new_status":        queueStatus,
		"source":            enumString("ONLINE", "WALK_IN", "STAFF_ASSISTED"),
		"service_id":        uuidV7,
		"location_id":       uuidV7,
		"counter_id":        uuidV7,
		"capacity_released": boolean,
		"policy_version":    enumString("QUEUE_POLICY_V1"),
		"call_number":       boundedInteger(0, 5),
		"restore_cycle":     boundedInteger(0, 1),
		"deadline_at":       utcTimestamp,
		"deadline_revision": boundedInteger(0, 1_000),
	},
	EntityCounterSession: {
		"status":      enumString("OPEN", "CLOSED"),
		"counter_id":  uuidV7,
		"service_id":  uuidV7,
		"location_id": uuidV7,
		"officer_id":  uuidV7,
		"opened_at":   utcTimestamp,
		"closed_at":   utcTimestamp,
	},
	EntityReportExport: {
		"format":      enumString("CSV"),
		"range_start": utcTimestamp,
		"range_end":   utcTimestamp,
		"location_id": uuidV7,
		"expires_at":  utcTimestamp,
	},
	EntityOutboxEvent: {
		"event_version": boundedInteger(1, 1),
		"status":        enumString("PENDING", "PROCESSING", "DELIVERED", "FAILED", "DEAD_LETTER"),
		"attempt_count": boundedInteger(0, 100),
	},
	EntityOrganization: {
		"status":   activeStatus,
		"timezone": ianaTimezone,
	},
	EntityLocation: {
		"status":   activeStatus,
		"timezone": ianaTimezone,
	},
	EntityService: {
		"status":                   activeStatus,
		"prefix":                   queuePrefix,
		"average_duration_minutes": boundedNumber(0, 1_440),
		"capacity":                 boundedInteger(0, 100_000),
		"booking_horizon_days":     boundedInteger(0, 30),
		"cutoff_minutes":           boundedInteger(0, 240),
	},
	EntityCapacity: {
		"service_id":  uuidV7,
		"location_id": uuidV7,
		"visit_date":  calendarDate,
		"capacity":    boundedInteger(0, 100_000),
	},
	EntitySchedule: {
		"service_id":  uuidV7,
		"location_id": uuidV7,
		"day_of_week": enumString("MONDAY", "TUESDAY", "WEDNESDAY", "THURSDAY", "FRIDAY", "SATURDAY", "SUNDAY"),
		"start_time":  clockTime,
		"end_time":    clockTime,
		"capacity":    boundedInteger(0, 100_000),
		"status":      enumString("ACTIVE", "INACTIVE", "CLOSED"),
	},
	EntityHoliday: {
		"location_id": uuidV7,
		"service_id":  uuidV7,
		"date":        calendarDate,
		"start_time":  clockTime,
		"end_time":    clockTime,
		"capacity":    boundedInteger(0, 100_000),
		"status":      activeStatus,
		"closure_type": enumString(
			"FULL_DAY", "PARTIAL_DAY", "REGISTRATION_ONLY",
		),
	},
	EntityCheckInPolicy: {
		"mechanism":              enumString("ONSITE_QR", "LOCATION_CODE", "STAFF_ASSISTED"),
		"opens_before_minutes":   boundedInteger(0, 10_080),
		"deadline_after_minutes": boundedInteger(0, 10_080),
		"qr_validity_minutes":    boundedInteger(0, 10_080),
	},
	EntityLatenessPolicy: {
		"arrival_tolerance_minutes": boundedInteger(0, 10_080),
		"extension_limit_minutes":   boundedInteger(0, 10_080),
		"restore_window_minutes":    boundedInteger(0, 10_080),
	},
	EntityCounter: {
		"status":      activeStatus,
		"number":      boundedInteger(1, 10_000),
		"location_id": uuidV7,
	},
	EntityCounterService: {
		"counter_id":  uuidV7,
		"service_id":  uuidV7,
		"location_id": uuidV7,
		"enabled":     boolean,
	},
	EntityUser: {
		"status":       activeStatus,
		"role_id":      uuidV7,
		"location_ids": uuidV7List(100),
	},
	EntityRole: {
		"status": activeStatus,
	},
	EntityPermission: {
		"enabled": boolean,
		"role_id": uuidV7,
	},
}

var sensitiveKeyFragments = []string{
	"password",
	"credential",
	"secret",
	"token",
	"apikey",
	"otp",
	"phone",
	"customername",
	"proof",
	"internalnote",
	"additionalfield",
}

var (
	queueStatus  = enumString("BOOKED", "CHECKED_IN", "CALLED", "SERVING", "COMPLETED", "SKIPPED", "CANCELLED", "NO_SHOW", "EXPIRED")
	activeStatus = enumString("ACTIVE", "INACTIVE")
)

// AllowedFields returns the sorted field-level allowlist for an entity. An
// unknown entity has no allowed fields.
func AllowedFields(entity EntityType) []string {
	policy := fieldPolicies[entity]
	fields := make([]string, 0, len(policy))
	for field := range policy {
		fields = append(fields, field)
	}
	sort.Strings(fields)
	return fields
}

// Redact constructs a new payload containing only fields with explicit,
// entity-specific value validators. Unknown fields, sensitive keys, and values
// outside their documented safe shapes are omitted.
func Redact(entity EntityType, input map[string]any) map[string]any {
	output := make(map[string]any)
	policy, ok := fieldPolicies[entity]
	if !ok {
		return output
	}

	for key, value := range input {
		validate, ok := policy[key]
		if !ok || sensitiveKey(key) {
			continue
		}
		if safe, ok := validate(value); ok {
			output[key] = safe
		}
	}
	return output
}

func sensitiveKey(key string) bool {
	normalized := strings.Map(func(character rune) rune {
		if unicode.IsLetter(character) || unicode.IsDigit(character) {
			return unicode.ToLower(character)
		}
		return -1
	}, key)
	for _, fragment := range sensitiveKeyFragments {
		if strings.Contains(normalized, fragment) {
			return true
		}
	}
	return false
}

func enumString(values ...string) fieldValidator {
	allowed := make(map[string]struct{}, len(values))
	for _, value := range values {
		allowed[value] = struct{}{}
	}
	return func(value any) (any, bool) {
		text, ok := value.(string)
		if !ok {
			return nil, false
		}
		_, ok = allowed[text]
		return text, ok
	}
}

func uuidV7(value any) (any, bool) {
	text, ok := value.(string)
	return text, ok && uuidV7Pattern.MatchString(text)
}

func uuidV7List(maximum int) fieldValidator {
	return func(value any) (any, bool) {
		items, ok := value.([]string)
		if !ok || len(items) > maximum {
			return nil, false
		}
		copyOfItems := make([]string, len(items))
		for index, item := range items {
			if _, ok := uuidV7(item); !ok {
				return nil, false
			}
			copyOfItems[index] = item
		}
		return copyOfItems, true
	}
}

func queuePrefix(value any) (any, bool) {
	text, ok := value.(string)
	return text, ok && queuePrefixPattern.MatchString(text)
}

func boolean(value any) (any, bool) {
	result, ok := value.(bool)
	return result, ok
}

func boundedInteger(minimum, maximum int64) fieldValidator {
	return func(value any) (any, bool) {
		number, ok := integerValue(value)
		return value, ok && number >= minimum && number <= maximum
	}
}

func integerValue(value any) (int64, bool) {
	switch typed := value.(type) {
	case int:
		return int64(typed), true
	case int8:
		return int64(typed), true
	case int16:
		return int64(typed), true
	case int32:
		return int64(typed), true
	case int64:
		return typed, true
	case uint:
		if uint64(typed) > math.MaxInt64 {
			return 0, false
		}
		return int64(typed), true
	case uint8:
		return int64(typed), true
	case uint16:
		return int64(typed), true
	case uint32:
		return int64(typed), true
	case uint64:
		if typed > math.MaxInt64 {
			return 0, false
		}
		return int64(typed), true
	case json.Number:
		number, err := typed.Int64()
		return number, err == nil
	default:
		return 0, false
	}
}

func boundedNumber(minimum, maximum float64) fieldValidator {
	return func(value any) (any, bool) {
		var number float64
		switch typed := value.(type) {
		case float32:
			number = float64(typed)
		case float64:
			number = typed
		default:
			integer, ok := integerValue(value)
			if !ok {
				return nil, false
			}
			number = float64(integer)
		}
		return value, !math.IsNaN(number) && !math.IsInf(number, 0) && number >= minimum && number <= maximum
	}
}

func utcTimestamp(value any) (any, bool) {
	timestamp, ok := value.(time.Time)
	if !ok || timestamp.IsZero() {
		return nil, false
	}
	_, offset := timestamp.Zone()
	if offset != 0 {
		return nil, false
	}
	return timestamp.UTC(), true
}

func calendarDate(value any) (any, bool) {
	text, ok := value.(string)
	if !ok {
		return nil, false
	}
	parsed, err := time.Parse("2006-01-02", text)
	return text, err == nil && parsed.Format("2006-01-02") == text
}

func clockTime(value any) (any, bool) {
	text, ok := value.(string)
	return text, ok && clockPattern.MatchString(text)
}

func ianaTimezone(value any) (any, bool) {
	text, ok := value.(string)
	if !ok || len(text) == 0 || len(text) > 64 || strings.Contains(text, "..") {
		return nil, false
	}
	_, err := time.LoadLocation(text)
	return text, err == nil
}
