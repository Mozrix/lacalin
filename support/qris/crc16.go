package qris

import "strings"

// crc16Table is the CRC-16/CCITT-FALSE table (polynomial 0x1021, no reflection),
// which is the checksum EMVCo QRIS requires on tag 63.
var crc16Table = buildCRC16Table()

func buildCRC16Table() [256]uint16 {
	var table [256]uint16

	for i := range table {
		crc := uint16(i) << 8
		for range 8 {
			if crc&0x8000 != 0 {
				crc = crc<<1 ^ 0x1021
			} else {
				crc <<= 1
			}
		}
		table[i] = crc
	}

	return table
}

// CRC16 returns the CRC-16/CCITT-FALSE checksum, seeded with 0xFFFF, as the
// four upper-case hexadecimal digits QRIS expects.
func CRC16(data string) string {
	crc := uint16(0xFFFF)

	for i := range len(data) {
		crc = crc<<8 ^ crc16Table[byte(crc>>8)^data[i]]
	}

	return strings.ToUpper(hex4(crc))
}

func hex4(v uint16) string {
	const digits = "0123456789abcdef"

	out := make([]byte, 4)
	for i := range out {
		out[3-i] = digits[v&0xF]
		v >>= 4
	}

	return string(out)
}
