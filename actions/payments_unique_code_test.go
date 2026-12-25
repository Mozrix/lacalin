package actions

import (
	"math"
	"testing"

	"go.laravel.com/numeric"
)

// TestTakenCodesCountsFromWholeRupiah proves a spoken-for amount is mapped to
// its slot by whole rupiah: float noise from the ::float8 cast must not push
// 25000 under 25000-25000 and free a slot another charge already holds.
func TestTakenCodesCountsFromWholeRupiah(t *testing.T) {
	base := numeric.MustParse("25000")

	taken := takenCodes([]float64{25000.000000000004, 25000.999999999996}, base)

	for _, code := range []int{0, 1} {
		if _, used := taken[code]; !used {
			t.Fatalf("code %d was not marked taken: %v", code, taken)
		}
	}
}

// TestTakenCodesDropsAmountsOutsideTheBand keeps an amount from another base's
// band from occupying a slot this charge can never reach.
func TestTakenCodesDropsAmountsOutsideTheBand(t *testing.T) {
	base := numeric.MustParse("25000")

	taken := takenCodes([]float64{24000, 26000}, base)

	if _, used := taken[-1000]; used {
		t.Fatalf("an amount below the band took a slot: %v", taken)
	}
	if _, used := taken[1000]; used {
		t.Fatalf("an amount above the band took a slot: %v", taken)
	}
	if len(taken) != 0 {
		t.Fatalf("taken = %v, want empty", taken)
	}
}

// TestSmallestFreeCodePrefersZeroThenOverflows pins the allocation order: the
// plain price first, the cheap band before the overflow band, and a refusal
// once every slot is spoken for.
func TestSmallestFreeCodePrefersZeroThenOverflows(t *testing.T) {
	if code, ok := smallestFreeCode(nil); !ok || code != 0 {
		t.Fatalf("empty band picked %d (ok=%v), want 0", code, ok)
	}

	full := map[int]struct{}{}
	for code := 0; code <= uniqueCodePreferredMax; code++ {
		full[code] = struct{}{}
	}
	if code, ok := smallestFreeCode(full); !ok || code != uniqueCodePreferredMax+1 {
		t.Fatalf("full cheap band picked %d (ok=%v), want %d", code, ok, uniqueCodePreferredMax+1)
	}

	for code := uniqueCodePreferredMax + 1; code <= uniqueCodeMax; code++ {
		full[code] = struct{}{}
	}
	if code, ok := smallestFreeCode(full); ok || code != 0 {
		t.Fatalf("exhausted band picked %d (ok=%v), want a refusal", code, ok)
	}
}

// TestExhaustedCodeErrorAnswersConflict keeps the retry-later hint an HTTP
// conflict instead of a server fault, so the counter knows to try again.
func TestExhaustedCodeErrorAnswersConflict(t *testing.T) {
	if status := (exhaustedCodeError{}).StatusCode(); status != 409 {
		t.Fatalf("exhausted status = %d, want 409", status)
	}
	if code := (exhaustedCodeError{}).Error(); code != ErrUniqueCodeExhausted.Error() {
		t.Fatalf("exhausted message = %q, want %q", code, ErrUniqueCodeExhausted.Error())
	}
}

// TestUniqueCodeBandCoversWholeRupiah guards the band edges against a rounding
// slip: the lowest and highest codes must both map to themselves.
func TestUniqueCodeBandCoversWholeRupiah(t *testing.T) {
	base := numeric.MustParse("15000")
	amounts := []float64{math.Round(base.Float64()), base.Float64() + uniqueCodeMax}

	taken := takenCodes(amounts, base)

	if len(taken) != 2 {
		t.Fatalf("taken = %v, want codes 0 and %d", taken, uniqueCodeMax)
	}
	for _, code := range []int{0, uniqueCodeMax} {
		if _, used := taken[code]; !used {
			t.Fatalf("code %d missing from %v", code, taken)
		}
	}
}
