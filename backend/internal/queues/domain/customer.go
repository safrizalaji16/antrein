package queues

import (
	"regexp"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/safrizalaji16/antrein/backend/internal/platform/fault"
)

var e164Pattern = regexp.MustCompile(`^\+[1-9][0-9]{7,14}$`)

// Customer is the minimal identity collected for one ticket.
type Customer struct {
	Name  string
	Phone string // normalized E.164
}

// NewCustomer normalizes and validates identity input.
func NewCustomer(name, phone string) (Customer, error) {
	problems := fault.Fields{}
	name = strings.Join(strings.Fields(name), " ")
	length := utf8.RuneCountInString(name)
	invalid := strings.ContainsFunc(name, func(character rune) bool {
		return !unicode.IsLetter(character) && !unicode.IsMark(character) && !strings.ContainsRune(" .'’-,", character)
	})
	switch {
	case length < 2 || length > 80 || !strings.ContainsFunc(name, unicode.IsLetter):
		problems.Add("fullName", "Isi nama lengkap, 2 sampai 80 karakter.")
	case invalid:
		problems.Add("fullName", "Nama hanya boleh berisi huruf, spasi, titik, koma, tanda petik, dan strip.")
	}
	normalized, ok := NormalizePhone(phone)
	if !ok {
		problems.Add("phone", "Isi nomor telepon yang benar, misalnya 0812 3456 7890.")
	}
	return Customer{Name: name, Phone: normalized}, problems.Err()
}

// NormalizePhone converts local Indonesian input to E.164.
func NormalizePhone(input string) (string, bool) {
	var builder strings.Builder
	for index, character := range strings.TrimSpace(input) {
		switch {
		case character >= '0' && character <= '9', character == '+' && index == 0:
			builder.WriteRune(character)
		case strings.ContainsRune(" -.()", character):
		default:
			return "", false
		}
	}
	value := builder.String()
	switch {
	case strings.HasPrefix(value, "0") && !strings.HasPrefix(value, "00"):
		value = "+62" + value[1:]
	case strings.HasPrefix(value, "62"):
		value = "+" + value
	case strings.HasPrefix(value, "8"):
		value = "+62" + value
	}
	if strings.HasPrefix(value, "+620") {
		value = "+62" + value[4:]
	}
	if !e164Pattern.MatchString(value) || (strings.HasPrefix(value, "+62") && (len(value) < 11 || len(value) > 16)) {
		return "", false
	}
	return value, true
}

// Alias is the only name form officers see: first name plus one initial.
func Alias(name string) string {
	parts := strings.Fields(name)
	if len(parts) == 0 {
		return ""
	}
	if len(parts) == 1 {
		return parts[0]
	}
	initial, _ := utf8.DecodeRuneInString(parts[len(parts)-1])
	return parts[0] + " " + string(unicode.ToUpper(initial)) + "."
}

// MaskPhone keeps the last four digits only.
func MaskPhone(phone string) string {
	const mask = "••••••"
	if len(phone) < 8 {
		return mask
	}
	return mask + phone[len(phone)-4:]
}

// SearchTerms are the normalized name values indexed for exact search.
func SearchTerms(name string) []string {
	folded := strings.ToLower(strings.Join(strings.Fields(name), " "))
	terms := []string{folded}
	for _, part := range strings.Fields(folded) {
		if part = strings.Trim(part, ".,'’-"); utf8.RuneCountInString(part) >= 2 && part != folded {
			terms = append(terms, part)
		}
	}
	return terms
}
