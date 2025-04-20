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
	var imei string
	for {
		conn.SetReadDeadline(time.Now().Add(60 * time.Second))
		payload := make([]byte, 2048)
		totalByte, err := conn.Read(payload)
		if err != nil {
			if imei != "" {
				logCodec.Warn(fmt.Sprintf("read data : %s", err))
			} else {
				logCodec.Warn(fmt.Sprintf("device %s read data : %s", imei, err))
			}
			break
		}

		// TODO : Uncomment this when migrate server
		// respData, next := service.CodecHandler(&imei, payload, totalByte)
		_, next := service.CodecHandler(&imei, payload, totalByte)
		if !next {
			break
		}
		// TODO : Uncomment this when migrate server
		// if next {
		// 	conn.SetWriteDeadline(time.Now().Add(10 * time.Second))
		// 	_, err := conn.Write(respData)
		// 	if err != nil {
		// 		if imei != "" {
		// 			logCodec.Warn(fmt.Sprintf("write data response : %s", err))
		// 		} else {
		// 			logCodec.Warn(fmt.Sprintf("device %s write data response : %s", imei, err))
		// 		}
		// 		break
		// 	}
		// } else {
		// 	break
		// }
	}
	//TODO : here codec12
	service.CodecControl()
	if imei != "" {
		logCodec.Warn(fmt.Sprintf("device %s disconnected", imei))
	}
}
