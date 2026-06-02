package controller

import (
	"device_hub_service/service"
	"device_hub_service/util/logger"
	"fmt"
	"log/slog"
	"net"
	"time"
)

var (
	logCodec *slog.Logger = logger.GetLogger("controller")
)

func CodecConn(conn net.Conn) {
	defer conn.Close()
	var vehicleID *uint32
	var isTimeout bool = false

	for {
		conn.SetReadDeadline(time.Now().Add(120 * time.Second))
		payload := make([]byte, 2048)
		totalByte, err := conn.Read(payload)
		if err != nil {
			if netErr, ok := err.(net.Error); ok && netErr.Timeout() {
				logCodec.Info("Read timeout, to ControlStarter")
				isTimeout = true
				break
			} else {
				if vehicleID == nil {
					logCodec.Warn(fmt.Sprintf("read data error : %s", err))
				} else {
					logCodec.Warn(fmt.Sprintf("vehicle %d read data error : %s", *vehicleID, err))
				}
				return
			}
		}

		// TODO : Uncomment this when migrate server
		respData, next := service.CodecHandler(&vehicleID, payload, totalByte)
		// _, next := service.CodecHandler(&vehicleID, payload, totalByte)

		if !next {
			break
		}

		// TODO : Uncomment this when migrate server
		if next {
			conn.SetWriteDeadline(time.Now().Add(20 * time.Second))
			_, err := conn.Write(respData)
			if err != nil {
				if vehicleID == nil {
					logCodec.Warn(fmt.Sprintf("write data response error : %s", err))
				} else {
					logCodec.Warn(fmt.Sprintf("vehicle %d write data error : %s", *vehicleID, err))
				}
				break
			}
		} else {
			break
		}
	}

	//TODO : If timeout excute control starter
	if isTimeout && vehicleID != nil {
		response, updateStarter, err := service.ControlStarter(vehicleID)
		if err != nil {
			logCodec.Warn(fmt.Sprintf("error create command control starter: %s", err))
		} else {
			// TODO : create check response teltonika before update starter
			ackReceived := false
			for i := 1; i <= 5; i++ {
				conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
				if _, err := conn.Write(response); err != nil {
					logCodec.Warn(fmt.Sprintf("error send command control starter: %s", err))
					continue
				}

				conn.SetReadDeadline(time.Now().Add(30 * time.Second))
				buf := make([]byte, 2048)
				n, err := conn.Read(buf)
				if err != nil {
					logCodec.Warn(fmt.Sprintf("error read data: %s", err))
					continue
				}

				ok, err := service.ValidatorResponse(buf[:n])
				if err != nil {
					logCodec.Warn(fmt.Sprintf("error parsing response data: %s", err))
					continue
				}

				if ok {
					ackReceived = true
					logCodec.Info(fmt.Sprintf("Valid ACK response received from vehicle %d", *vehicleID))

					updateStarter.UpdatedAt = time.Now().UTC()
					if err := service.UpdateStarter(updateStarter); err != nil {
						logCodec.Warn(fmt.Sprintf("error update control starter: %s", err))
					}
					break
				} else {
					logCodec.Warn(fmt.Sprintf("invalid ACK response from vehicle %d", *vehicleID))
				}
			}

			if !ackReceived {
				logCodec.Warn(fmt.Sprintf("no valid ACK received from vehicle %d", *vehicleID))
			}
		}

		logCodec.Warn(fmt.Sprintf("vehicle %d disconnected", *vehicleID))
	}
}
