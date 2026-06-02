package redist

import (
	"context"
	"device_hub_service/util/logger"
	"log/slog"
	"os"
	"strconv"
	"sync"

	"github.com/redis/go-redis/v9"
)

type RedisClient struct {
	host   string
	port   uint16
	Client *redis.Client
	log    *slog.Logger
}

var (
	onceRedis     sync.Once
	redisInstance *RedisClient
	redisCtx      = context.Background()

	rdHost string
	rdPort uint16
)

func (r *RedisClient) Connect() {
	if r.Client == nil {
		r.log.Info("Connecting to Redis...")

		addr := r.host + ":" + strconv.Itoa(int(r.port))
		password := os.Getenv("REDIS_PASSWORD")
		db := 0

		if dbStr := os.Getenv("REDIS_DB"); dbStr != "" {
			if parsed, err := strconv.Atoi(dbStr); err == nil {
				db = parsed
			}
		}

		r.Client = redis.NewClient(&redis.Options{
			Addr:     addr,
			Password: password,
			DB:       db,
		})

		if err := r.Client.Ping(redisCtx).Err(); err != nil {
			r.log.Error("Failed to connect to Redis", slog.String("error", err.Error()))
			panic(err)
		}
		r.log.Info("Redis connected", slog.String("address", addr))
	}
}

func SetMessangerRD(host string, port uint16) {
	rdHost = host
	rdPort = port
}

func (r *RedisClient) Close() {
	if r.Client != nil {
		_ = r.Client.Close()
	}
}

func GetRedis() *RedisClient {
	onceRedis.Do(func() {
		redisInstance = &RedisClient{
			host: rdHost,
			port: rdPort,
			log:  logger.GetLogger("Redis"),
		}
	})
	return redisInstance
}

func Context() context.Context {
	return redisCtx
}
