// Package money reads the rupiah amount out of a bank or merchant notification
// the owner's Android listener captured, so a payment can be matched back to a
// QRIS intent without trusting the phone to parse it.
package money

import (
	"go.laravel.com/numeric"
)

// currencyMarks name the amount in a notification. A bare number could be an
// account tail or a timestamp, so only a number that follows one of these marks
// is read as money.
var currencyMarks = []string{"rp", "idr", "inr", ""}

// FromText returns the first rupiah amount in text, laid out as "Rp 30.247",
// "IDR 30,247.00", or "30.247". It answers false when the text carries no amount
// that reads as money.
func FromText(text string) (numeric.Decimal, bool) {
	lower := lowerASCII(text)

	for i := 0; i < len(lower); i++ {
		if lower[i] < '0' || lower[i] > '9' {
			continue
		}

		digits, next := scanNumber(lower, i)
		if digits == "" || !precededByAmountMark(lower, i) {
			i = next - 1

			continue
		}

		return numeric.MustParse(digits), true
	}

	return numeric.FromInt(0), false
}

// scanNumber reads one number along with what follows it, then returns its
// value with every thousands separator dropped and its decimal part kept. A
// trailing number shorter than three digits is read as an account tail or a fee
// and skipped, so "30.247.1234" resolves to 30,247 rather than 30,247.1234.
func scanNumber(text string, start int) (string, int) {
	var value, tail string
	cursor := start

	for cursor < len(text) {
		ch := text[cursor]

		switch {
		case ch >= '0' && ch <= '9':
			if tail != "" {
				tail += string(ch)
			} else {
				value += string(ch)
			}
		case ch == '.' || ch == ',':
			if tail != "" {
				return finishNumber(value, tail), cursor
			}
			tail = "."
		case ch == ' ' && tail != "":
			return finishNumber(value, tail), cursor
		default:
			return finishNumber(value, tail), cursor
		}

		cursor++
	}

	return finishNumber(value, tail), cursor
}

// finishNumber decides whether the last separator group was a thousands group
// (three digits, merged into the whole) or cents (one or two digits, kept).
func finishNumber(value, tail string) string {
	if tail == "" {
		return value
	}

	cents := tail[1:]
	if len(cents) == 3 {
		return value + cents
	}

	return value + "." + cents
}

// precededByAmountMark checks that the number starts a money value rather than
// continuing another one, so only text like "Rp " or "IDR" qualifies.
func precededByAmountMark(text string, start int) bool {
	if start == 0 {
		return true
	}

	before := text[:start]

	for _, mark := range currencyMarks {
		if mark == "" {
			return true
		}

		if len(before) >= len(mark) && before[len(before)-len(mark):] == mark {
			return true
		}
	}

	return false
}

// lowerASCII lower-cases the ASCII letters of text. Notification apps use ASCII
// for the currency mark, so no Unicode case folding is needed.
func lowerASCII(text string) string {
	out := []byte(text)

	for i, ch := range out {
		if ch >= 'A' && ch <= 'Z' {
			out[i] = ch + ('a' - 'A')
		}
	}

	return string(out)
}
