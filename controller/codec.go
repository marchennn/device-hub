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
	for {
		conn.SetReadDeadline(time.Now().Add(10 * time.Second))
		payload := make([]byte, 2048)
		totalByte, err := conn.Read(payload)
		if err != nil {
			if vehicleID == nil {
				logCodec.Warn(fmt.Sprintf("read data : %s", err))
			} else {
				logCodec.Warn(fmt.Sprintf("vehicle %d read data error : %s", *vehicleID, err))
			}
			break
		}

		// TODO : Uncomment this when migrate server
		respData, next := service.CodecHandler(&vehicleID, payload, totalByte)
		// _, next := service.CodecHandler(&vehicleID, payload, totalByte)
		if !next {
			break
		}
		// TODO : Uncomment this when migrate server
		if next {
			conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			_, err := conn.Write(respData)
			if err != nil {
				if vehicleID == nil {
					logCodec.Warn(fmt.Sprintf("write data response : %s", err))
				} else {
					logCodec.Warn(fmt.Sprintf("vehicle %d write data error : %s", *vehicleID, err))
				}
				break
			}
		} else {
			break
		}
	}

	if vehicleID != nil {
		if response, updateStarter, err := service.ControlStarter(vehicleID); err == nil {
			conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
			_, err := conn.Write(response)
			if err != nil {
				logCodec.Warn(fmt.Sprintf("error send command control starter : %s", err))
			} else {
				//TODO : create check response teltonika before update starter
				updateStarter.UpdatedAt = time.Now().UTC()
				err = service.UpdateStarter(updateStarter)
				if err != nil {
					logCodec.Warn(fmt.Sprintf("error update control starter : %s", err))
				}
			}
		} else {
			logCodec.Warn(fmt.Sprintf("error create command control starter : %s", err))
		}
		logCodec.Warn(fmt.Sprintf("vehicle %d disconnected", *vehicleID))
	}
}
