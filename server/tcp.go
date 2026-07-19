package server_tcp

import (
	"device_hub_service/controller"
	"device_hub_service/util/logger"
	"fmt"
	"log/slog"
	"net"
	"strconv"
)

type ServerTcp struct {
	host string
	port uint16
	log  *slog.Logger
	Done chan (string)
}

func (server *ServerTcp) Start() {
	address := net.JoinHostPort(server.host, strconv.Itoa(int(server.port)))
	server.log.Info(fmt.Sprintf("start server at : %s", address))
	listener, err := net.Listen("tcp", address)
	if err != nil {
		panic(fmt.Sprintf("error conn : %s", err))
	}
	go func() {
		for {
			conn, err := listener.Accept()
			if err != nil {
				server.Done <- fmt.Sprintf("error tcp connection : %s", err)
				continue
			}
			go controller.CodecConn(conn)
		}
	}()
}

func GetTcpServer(host string, port uint16) *ServerTcp {
	return &ServerTcp{
		host: host,
		port: port,
		log:  logger.GetLogger("tcp server"),
		Done: make(chan (string)),
	}
}
