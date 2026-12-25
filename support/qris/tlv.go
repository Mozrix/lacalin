// Package qris turns a merchant's static EMVCo QRIS payload into a dynamic one
// that carries the exact transaction amount, so a buyer's wallet fills the
// nominal in by itself.
package qris

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
)

var (
	ErrNotQRIS        = errors.New("qris: payload is not QRIS")
	ErrBadChecksum    = errors.New("qris: CRC16-CCITT checksum mismatch")
	ErrMalformedTLV   = errors.New("qris: malformed TLV payload")
	ErrAmountInvalid  = errors.New("qris: amount must be greater than zero")
	ErrMissingTag     = errors.New("qris: required tag is missing")
	ErrNotDynamicType = errors.New("qris: payload is not a static QRIS")
)

// Tag identifiers this package reads or writes. The rest of the payload is
// carried through untouched so the merchant's account and fee data survive.
const (
	tagPayloadFormat = "00"
	tagPointOfInit   = "01"
	tagMerchantName  = "59"
	tagAmount        = "54"
	tagCRC           = "63"

	// Point-of-initialisation values: 11 is a reusable merchant sticker, 12 is a
	// QR that embeds the amount for this one sale.
	pointOfInitStatic  = "11"
	pointOfInitDynamic = "12"
)

// TLV is one EMVCo tag-length-value field. Lengths are two characters, so a
// value longer than 99 bytes cannot be represented.
type TLV struct {
	Tag   string
	Value string
}

// Parse splits a payload into its fields in wire order, rejecting anything that
// cannot be a well-formed TLV chain.
func Parse(payload string) ([]TLV, error) {
	var fields []TLV

	for rest := payload; rest != ""; {
		if len(rest) < 4 {
			return nil, fmt.Errorf("%w: trailing %q", ErrMalformedTLV, rest)
		}

		tag := rest[:2]
		length, err := strconv.Atoi(rest[2:4])
		if err != nil {
			return nil, fmt.Errorf("%w: bad length for tag %s", ErrMalformedTLV, tag)
		}
		if len(rest) < 4+length {
			return nil, fmt.Errorf("%w: tag %s wants %d bytes", ErrMalformedTLV, tag, length)
		}

		fields = append(fields, TLV{Tag: tag, Value: rest[4 : 4+length]})
		rest = rest[4+length:]
	}

	return fields, nil
}

// Build serialises fields back into a payload, refusing values whose length no
// two-digit prefix could describe.
func Build(fields []TLV) (string, error) {
	var out strings.Builder

	for _, f := range fields {
		if len(f.Value) > 99 {
			return "", fmt.Errorf("%w: tag %s value is %d bytes", ErrMalformedTLV, f.Tag, len(f.Value))
		}

		out.WriteString(f.Tag)
		out.WriteString(fmt.Sprintf("%02d", len(f.Value)))
		out.WriteString(f.Value)
	}

	return out.String(), nil
}
