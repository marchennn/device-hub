package controller

import (
	"device_hub_service/registry"
	"device_hub_service/service"
	"device_hub_service/util/codec"
	"device_hub_service/util/logger"
	"fmt"
	"log/slog"
	"net"
	"time"
)

var (
	logCodec *slog.Logger = logger.GetLogger("controller")
)

type readResult struct {
	n   int
	err error
}

func CodecConn(conn net.Conn) {
	defer conn.Close()

	var vehicleID *uint32
	var registered bool
	trigger := make(chan struct{}, 1)

	defer func() {
		if vehicleID != nil {
			registry.Deregister(*vehicleID, trigger)
			if err := service.ClearConnectionState(*vehicleID); err != nil {
				logCodec.Warn(fmt.Sprintf("vehicle %d clear connection state error : %s", *vehicleID, err))
			}
		}
	}()

	// scratch is the raw per-Read buffer, reused by the reader goroutine.
	// accum holds bytes read but not yet consumed as a complete packet --
	// TCP is a byte stream, so a single Read may return a partial packet,
	// exactly one packet, or several concatenated together (see
	// util/codec.ExtractPacket). Only the main goroutine below ever touches
	// accum.
	scratch := make([]byte, 2048)
	var accum []byte
	readResultCh := make(chan readResult, 1)
	readReqCh := make(chan struct{}, 1)
	defer close(readReqCh)

	// The reader goroutine owns every conn.Read call and never touches
	// deadlines itself -- deadlines are set exclusively from the main
	// goroutine below (via armRead), so a forced interrupt can never race
	// against the reader re-arming its own deadline.
	go func() {
		for range readReqCh {
			n, err := conn.Read(scratch)
			readResultCh <- readResult{n, err}
		}
	}()

	armRead := func() {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		readReqCh <- struct{}{}
	}
	armRead()

	interrupting := false

	for {
		select {
		case res := <-readResultCh:
			if res.err != nil {
				if netErr, ok := res.err.(net.Error); ok && netErr.Timeout() {
					wasInterrupt := interrupting
					interrupting = false
					if wasInterrupt {
						logCodec.Info("live trigger received, checking pending controls")
					} else {
						logCodec.Info("Read timeout, checking pending controls")
					}
					if vehicleID != nil {
						deliverStarterControl(conn, *vehicleID)
						deliverGeofenceControl(conn, *vehicleID)
					}
					armRead()
					continue
				}
				if vehicleID == nil {
					logCodec.Warn(fmt.Sprintf("read data error : %s", res.err))
				} else {
					logCodec.Warn(fmt.Sprintf("vehicle %d read data error : %s", *vehicleID, res.err))
				}
				return
			}

			// Real data raced a just-issued interrupt: don't lose the
			// pending trigger, requeue it for the next loop iteration.
			if interrupting {
				interrupting = false
				select {
				case trigger <- struct{}{}:
				default:
				}
			}

			accum = append(accum, scratch[:res.n]...)

			for {
				packet, consumed, ok := codec.ExtractPacket(accum)
				if !ok {
					break
				}
				accum = accum[consumed:]

				respData, next := service.CodecHandler(&vehicleID, packet)
				if !next {
					return
				}

				conn.SetWriteDeadline(time.Now().Add(20 * time.Second))
				if _, err := conn.Write(respData); err != nil {
					if vehicleID == nil {
						logCodec.Warn(fmt.Sprintf("write data response error : %s", err))
					} else {
						logCodec.Warn(fmt.Sprintf("vehicle %d write data error : %s", *vehicleID, err))
					}
					return
				}

				if vehicleID != nil {
					if err := service.SetConnectionState(*vehicleID); err != nil {
						logCodec.Warn(fmt.Sprintf("vehicle %d set connection state error : %s", *vehicleID, err))
					}
					if !registered {
						registered = true
						registry.Register(*vehicleID, trigger)
						if service.HasPendingStarterControl(*vehicleID) {
							deliverStarterControl(conn, *vehicleID)
						}
						deliverGeofenceControl(conn, *vehicleID)
					}
				}
			}

			if len(accum) > codec.MaxPacketSize {
				if vehicleID == nil {
					logCodec.Warn("malformed or oversized packet stream, closing connection")
				} else {
					logCodec.Warn(fmt.Sprintf("vehicle %d malformed or oversized packet stream, closing connection", *vehicleID))
				}
				return
			}

			armRead()

		case <-trigger:
			interrupting = true
			conn.SetReadDeadline(time.Now())
		}
	}
}
