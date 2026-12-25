package qris

import (
	"fmt"
	"sort"
	"strings"

	"go.laravel.com/numeric"
)

// Validate checks that a payload is a QRIS merchant string with an intact
// checksum, reporting the merchant name it carries.
func Validate(payload string) (string, error) {
	fields, err := Parse(payload)
	if err != nil {
		return "", err
	}

	if len(fields) < 3 || fields[0].Tag != tagPayloadFormat {
		return "", ErrNotQRIS
	}
	if err := checkCRC(fields); err != nil {
		return "", err
	}
	if find(fields, tagPointOfInit) == "" {
		return "", fmt.Errorf("%w: tag %s", ErrMissingTag, tagPointOfInit)
	}

	return find(fields, tagMerchantName), nil
}

// Dynamic converts a static payload into a dynamic one for the given amount:
// tag 01 flips to 12, tag 54 carries the nominal, and the checksum is recomputed.
// Fields it does not touch keep their original order and values.
func Dynamic(payload string, amount numeric.Decimal) (string, error) {
	if amount.Sign() <= 0 {
		return "", ErrAmountInvalid
	}

	fields, err := Parse(payload)
	if err != nil {
		return "", err
	}
	if err := checkCRC(fields); err != nil {
		return "", err
	}
	if find(fields, tagPointOfInit) != pointOfInitStatic {
		return "", ErrNotDynamicType
	}

	withoutCRC, err := Build(rewrite(fields, amount.String()))
	if err != nil {
		return "", err
	}

	return withCRC(withoutCRC), nil
}

// rewrite sets the point-of-initialisation and amount tags, replacing them in
// place when present and otherwise inserting them in tag order. The result stays
// sorted by tag, which is what the EMVCo spec asks for and what wallets expect.
func rewrite(fields []TLV, amount string) []TLV {
	out := make([]TLV, 0, len(fields)+1)
	seenAmount := false

	for _, f := range fields {
		if f.Tag == tagCRC {
			continue
		}

		if f.Tag == tagPointOfInit {
			out = append(out, TLV{Tag: f.Tag, Value: pointOfInitDynamic})

			continue
		}

		if f.Tag == tagAmount {
			out = append(out, TLV{Tag: f.Tag, Value: amount})
			seenAmount = true

			continue
		}

		if !seenAmount && f.Tag > tagAmount {
			out = append(out, TLV{Tag: tagAmount, Value: amount})
			seenAmount = true
		}

		out = append(out, f)
	}

	if !seenAmount {
		out = append(out, TLV{Tag: tagAmount, Value: amount})
	}

	sort.SliceStable(out, func(i, j int) bool { return out[i].Tag < out[j].Tag })

	return out
}

// checkCRC compares the payload's tag 63 against the checksum of everything
// before it.
func checkCRC(fields []TLV) error {
	if len(fields) < 2 || fields[len(fields)-1].Tag != tagCRC {
		return fmt.Errorf("%w: tag %s must be last", ErrNotQRIS, tagCRC)
	}

	body, err := Build(fields[:len(fields)-1])
	if err != nil {
		return err
	}

	if !strings.EqualFold(CRC16(body+"6304"), fields[len(fields)-1].Value) {
		return ErrBadChecksum
	}

	return nil
}

// withCRC appends tag 63 and its checksum, closing a payload.
func withCRC(body string) string {
	head := body + tagCRC + "04"

	return head + CRC16(head)
}

func find(fields []TLV, tag string) string {
	for _, f := range fields {
		if f.Tag == tag {
			return f.Value
		}
	}

	return ""
}
