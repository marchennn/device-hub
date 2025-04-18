package connection

import (
	"device_hub_service/util/logger"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/rabbitmq/amqp091-go"
)

type MessageBroker struct {
	url        string
	Connection *amqp091.Connection
	log        *slog.Logger
}

var (
	onceMessageBroker sync.Once
	rabbitBroker      *MessageBroker
	messageBrokerUrl  string
)

func (mbk *MessageBroker) Connect() {
	if mbk.Connection == nil {
		mbk.log.Info("connect to rabbitmq broker")
		conn, err := mbk.connectMessageBroker()
		if err != nil {
			panic(fmt.Sprintf("amq error : %s", err))
		}
		mbk.Connection = conn
		notifyClose := conn.NotifyClose(make(chan *amqp091.Error))
		go func() {
			for err := range notifyClose {
				mbk.log.Warn(fmt.Sprintf("rabbitmq error : %s", err))
				for {
					conn, err := mbk.connectMessageBroker()
					if err == nil {
						mbk.Connection = conn
						notifyClose = conn.NotifyClose(make(chan *amqp091.Error))
						break
					}
					mbk.log.Warn(fmt.Sprintf("rabbitmq reconnect failed : %s", err))
					time.Sleep(5 * time.Second)
				}
			}
		}()
	}
}

func (mbk *MessageBroker) Close() {
	if mbk.Connection != nil {
		mbk.Connection.Close()
		mbk.Connection = nil
	}
}

func (mbk *MessageBroker) connectMessageBroker() (*amqp091.Connection, error) {
	conn, err := amqp091.Dial(mbk.url)
	return conn, err
}

func SetMessangerBrokerURL(url string) {
	messageBrokerUrl = url
}

func GetMessageBroker() *MessageBroker {
	onceMessageBroker.Do(func() {
		rabbitBroker = &MessageBroker{
			url: messageBrokerUrl,
			log: logger.GetLogger("Message Broker"),
		}
	})
	return rabbitBroker
}
