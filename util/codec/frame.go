package codec

import (
	"bytes"
	"encoding/binary"
)

// MaxPacketSize bounds how large a single accumulated packet is allowed to
// grow before the stream is treated as corrupt. Callers that accumulate
// bytes across multiple Reads should abort the connection once their
// buffer exceeds this without ExtractPacket ever returning ok.
const MaxPacketSize = 8192

var zeroPreamble = []byte{0, 0, 0, 0}

// ExtractPacket looks at the start of buf for one complete Teltonika
// packet -- either the 2-byte-length-prefixed IMEI handshake, or a
// 4-byte-zero-preamble Codec8/8E/12 packet -- and returns it along with how
// many leading bytes of buf it occupies.
//
// TCP delivers a byte stream, not discrete messages: a single conn.Read can
// return a partial packet, exactly one packet, or several packets
// concatenated together. Callers must not assume one Read equals one
// packet; instead they should accumulate Read output into a buffer and call
// ExtractPacket in a loop, feeding it leftover bytes (buf[consumed:]) after
// each successful extraction and reading more when ok is false.
func ExtractPacket(buf []byte) (packet []byte, consumed int, ok bool) {
	if len(buf) >= 4 && bytes.Equal(buf[:4], zeroPreamble) {
		if len(buf) < 8 {
			return nil, 0, false
		}
		declaredLen := binary.BigEndian.Uint32(buf[4:8])
		total := int(declaredLen) + 12
		if len(buf) < total {
			return nil, 0, false
		}
		return buf[:total], total, true
	}

	if len(buf) < 2 {
		return nil, 0, false
	}
	declaredLen := binary.BigEndian.Uint16(buf[0:2])
	total := int(declaredLen) + 2
	if len(buf) < total {
		return nil, 0, false
	}
	return buf[:total], total, true
}
