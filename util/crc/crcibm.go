package crcibm

func reverseBits(value byte) byte {
	reversed := byte(0)
	for i := 0; i < 8; i++ {
		reversed |= ((value >> i) & 1) << (7 - i)
	}
	return reversed
}

func CRCCalculate(data []byte) uint16 {
	crc := uint16(0x0000)

	for _, b := range data {
		num := uint16(reverseBits(b))
		crc ^= num << 8
		for i := 0; i < 8; i++ {
			if crc&0x8000 != 0 {
				crc = (crc << 1) ^ 0x8005
			} else {
				crc <<= 1
			}
		}
		crc &= 0xFFFF
	}

	high := reverseBits(byte(crc >> 8))
	low := reverseBits(byte(crc & 0xFF))

	return uint16(high) | (uint16(low) << 8)
}

func CRCChecker(data []byte, crc uint16) bool {
	return CRCCalculate(data) == crc
}
