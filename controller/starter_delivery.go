package controller

import (
	"device_hub_service/service"
	"device_hub_service/util/codec"
	"fmt"
	"net"
	"time"
)

// deliverStarterControl sends the vehicle's pending starter-control command
// (if any) over conn, retrying up to 5 times until a valid ACK is received.
// It is a no-op (logged, not an error) when there is nothing pending.
// Shared by the idle-timeout fallback, the RabbitMQ live-trigger path, and
// the reconnect pending-check.
func deliverStarterControl(conn net.Conn, vehicleID uint32) {
	response, updateStarter, err := service.ControlStarter(&vehicleID)
	if err != nil {
		logCodec.Warn(fmt.Sprintf("error create command control starter: %s", err))
		return
	}

	ackReceived := false
	for i := 1; i <= 5; i++ {
		conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		if _, err := conn.Write(response); err != nil {
			logCodec.Warn(fmt.Sprintf("error send command control starter: %s", err))
			continue
		}

		packet, err := readOnePacket(conn, 30*time.Second)
		if err != nil {
			logCodec.Warn(fmt.Sprintf("error read data: %s", err))
			continue
		}

		ok, err := service.ValidatorResponse(packet)
		if err != nil {
			logCodec.Warn(fmt.Sprintf("error parsing response data: %s", err))
			continue
		}

		if ok {
			ackReceived = true
			logCodec.Info(fmt.Sprintf("Valid ACK response received from vehicle %d", vehicleID))

			updateStarter.UpdatedAt = time.Now().UTC()
			if err := service.UpdateStarter(updateStarter); err != nil {
				logCodec.Warn(fmt.Sprintf("error update control starter: %s", err))
			}
			break
		}
		logCodec.Warn(fmt.Sprintf("invalid ACK response from vehicle %d", vehicleID))
	}

	if !ackReceived {
		logCodec.Warn(fmt.Sprintf("no valid ACK received from vehicle %d", vehicleID))
	}
}

// readOnePacket accumulates conn.Read output -- a single Read may return a
// partial packet or several concatenated together (see
// util/codec.ExtractPacket) -- until exactly one complete Teltonika packet
// is available, or timeout/size is exceeded. Any bytes left over after the
// packet are discarded: this is a single-shot helper for the ACK exchange,
// not a persistent stream reader like CodecConn's main loop.
func readOnePacket(conn net.Conn, timeout time.Duration) ([]byte, error) {
	conn.SetReadDeadline(time.Now().Add(timeout))

	var accum []byte
	scratch := make([]byte, 2048)
	for {
		if packet, _, ok := codec.ExtractPacket(accum); ok {
			return packet, nil
		}
		if len(accum) > codec.MaxPacketSize {
			return nil, fmt.Errorf("packet too large or malformed")
		}
		n, err := conn.Read(scratch)
		if err != nil {
			return nil, err
		}
		accum = append(accum, scratch[:n]...)
	}
}
