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
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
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
		// respData, next := service.CodecHandler(&vehicleID, payload, totalByte)
		_, next := service.CodecHandler(&vehicleID, payload, totalByte)
		if !next {
			break
		}
		// TODO : Uncomment this when migrate server
		// if next {
		// 	conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		// 	_, err := conn.Write(respData)
		// 	if err != nil {
		// 		if vehicleID == nil {
		// 			logCodec.Warn(fmt.Sprintf("write data response : %s", err))
		// 		} else {
		// 			logCodec.Warn(fmt.Sprintf("vehicle %d write data error : %s", *vehicleID, err))
		// 		}
		// 		break
		// 	}
		// } else {
		// 	break
		// }
	}
	//TODO : here codec12
	service.CodecControl()
	if vehicleID != nil {
		logCodec.Warn(fmt.Sprintf("vehicle %d disconnected", *vehicleID))
	}
}
