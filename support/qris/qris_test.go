package qris_test

import (
	"errors"
	"strings"
	"testing"

	"go.laravel.com/numeric"

	"app/support/qris"
)

// staticFixture is a minimal static merchant payload whose checksum is computed
// at build time, mirroring a shop's printed QRIS sticker. withAmount adds an
// existing tag 54 so replacement can be exercised.
func staticFixture(t *testing.T, withAmount bool) string {
	t.Helper()

	fields := []qris.TLV{
		{Tag: "00", Value: "01"},
		{Tag: "01", Value: "11"},
		{Tag: "26", Value: "0014ID.CO.QRIS.WWW0215ID10200123456780303UMI"},
		{Tag: "52", Value: "5814"},
		{Tag: "53", Value: "360"},
	}
	if withAmount {
		fields = append(fields, qris.TLV{Tag: "54", Value: "50000"})
	}
	fields = append(fields,
		qris.TLV{Tag: "58", Value: "ID"},
		qris.TLV{Tag: "59", Value: "Warung Bu Tini"},
		qris.TLV{Tag: "60", Value: "Jakarta"},
	)

	body, err := qris.Build(append(fields, qris.TLV{Tag: "63", Value: "0000"}))
	if err != nil {
		t.Fatalf("Build(fixture) error = %v", err)
	}

	return body[:len(body)-4] + qris.CRC16(body[:len(body)-4])
}

func TestCRC16MatchesEMVCoReference(t *testing.T) {
	// The EMVCo spec publishes "A1B2C3" style vectors; this pair is fixed here so
	// a change in polynomial or initial value fails loudly.
	if got := qris.CRC16(""); got != "FFFF" {
		t.Fatalf("CRC16 of empty input = %s, want FFFF", got)
	}
	if got := qris.CRC16("123456789"); got != "29B1" {
		t.Fatalf("CRC16 of 123456789 = %s, want 29B1", got)
	}
}

func TestParseRoundTripsPayload(t *testing.T) {
	payload := staticFixture(t, false)

	fields, err := qris.Parse(payload)
	if err != nil {
		t.Fatalf("Parse() error = %v", err)
	}
	if fields[0].Tag != "00" || fields[0].Value != "01" {
		t.Fatalf("first field = %+v, want tag 00 value 01", fields[0])
	}

	rebuilt, err := qris.Build(fields)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
	if rebuilt != payload {
		t.Fatalf("Build(Parse(payload)) = %q, want %q", rebuilt, payload)
	}
}

func TestParseRejectsTruncatedTLV(t *testing.T) {
	if _, err := qris.Parse("000201" + "0105ab"); !errors.Is(err, qris.ErrMalformedTLV) {
		t.Fatalf("Parse() error = %v, want ErrMalformedTLV", err)
	}
}

func TestValidateReportsMerchantNameAndChecksum(t *testing.T) {
	name, err := qris.Validate(staticFixture(t, false))
	if err != nil {
		t.Fatalf("Validate() error = %v", err)
	}
	if name != "Warung Bu Tini" {
		t.Fatalf("merchant name = %q", name)
	}

	broken := flipOneDigit(t, staticFixture(t, false))
	if _, err := qris.Validate(broken); !errors.Is(err, qris.ErrBadChecksum) {
		t.Fatalf("Validate(tampered) error = %v, want ErrBadChecksum", err)
	}
}

// flipOneDigit changes the merchant name, leaving tag 63 stale, which is what a
// forged or corrupted sticker looks like.
func flipOneDigit(t *testing.T, payload string) string {
	t.Helper()

	return strings.Replace(payload, "Warung Bu Tini", "Warung Bu Tino", 1)
}

func TestDynamicEmbedsAmountAndRecomputesChecksum(t *testing.T) {
	dynamic, err := qris.Dynamic(staticFixture(t, false), numeric.MustParse("47500"))
	if err != nil {
		t.Fatalf("Dynamic() error = %v", err)
	}

	fields, err := qris.Parse(dynamic)
	if err != nil {
		t.Fatalf("Parse(dynamic) error = %v", err)
	}
	if got := fieldValue(fields, "01"); got != "12" {
		t.Fatalf("tag 01 = %q, want 12 (dynamic)", got)
	}
	if got := fieldValue(fields, "54"); got != "47500" {
		t.Fatalf("tag 54 = %q, want 47500", got)
	}
	if fields[len(fields)-1].Tag != "63" {
		t.Fatalf("last tag = %q, want 63", fields[len(fields)-1].Tag)
	}
	if _, err := qris.Validate(dynamic); err != nil {
		t.Fatalf("Dynamic() payload fails Validate(): %v", err)
	}
	if !strings.Contains(dynamic, "Warung Bu Tini") {
		t.Fatalf("merchant name lost: %q", dynamic)
	}
}

func TestDynamicReplacesExistingAmountTag(t *testing.T) {
	payload := staticFixture(t, true)

	dynamic, err := qris.Dynamic(payload, numeric.MustParse("1000"))
	if err != nil {
		t.Fatalf("Dynamic() error = %v", err)
	}

	fields, _ := qris.Parse(dynamic)
	amounts := 0
	for _, f := range fields {
		if f.Tag == "54" {
			amounts++
		}
	}
	if amounts != 1 {
		t.Fatalf("tag 54 appears %d times, want 1", amounts)
	}
}

func TestDynamicRejectsZeroAmount(t *testing.T) {
	if _, err := qris.Dynamic(staticFixture(t, false), numeric.MustParse("0")); !errors.Is(err, qris.ErrAmountInvalid) {
		t.Fatalf("Dynamic(0) error = %v, want ErrAmountInvalid", err)
	}
}

func fieldValue(fields []qris.TLV, tag string) string {
	for _, f := range fields {
		if f.Tag == tag {
			return f.Value
		}
	}

	return ""
}
