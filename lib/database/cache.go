package database

import (
	"context"
	"errors"
	"fmt"

	"github.com/alicebob/miniredis"
	"github.com/redis/go-redis/v9"
)

type CacheConfig struct {
	RedisMasterHost string `json:"REDIS_MASTER_HOST"`
	RedisMasterPort int    `json:"REDIS_MASTER_PORT"`
	RedisMasterPass string `json:"REDIS_MASTER_PASSWORD"`

	RedisSlaveHost string `json:"REDIS_SLAVE_HOST"`
	RedisSlavePort int    `json:"REDIS_SLAVE_PORT"`
	RedisSlavePass string `json:"REDIS_SLAVE_PASSWORD"`
	RedisIndex     int    `json:"REDIS_INDEX"`
}
type Cache struct {
	Write, Read *redis.Client
}

func InitializeCache(config CacheConfig) (*Cache, error) {
	ctx := context.TODO()

	write := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf(
			"%s:%d",
			config.RedisMasterHost,
			config.RedisMasterPort),
		Password: config.RedisMasterPass,
		DB:       config.RedisIndex, // use default DB
	})

	if statusCmd := write.Ping(ctx); statusCmd.Val() != "PONG" {
		return nil, errors.New("failed to receive pong from redis master")
	}

	read := redis.NewClient(&redis.Options{
		Addr: fmt.Sprintf(
			"%s:%d",
			config.RedisSlaveHost,
			config.RedisSlavePort),
		Password: config.RedisSlavePass,
		DB:       config.RedisIndex, // use default DB
	})

	if statusCmd := read.Ping(ctx); statusCmd.Val() != "PONG" {
		return nil, errors.New("failed to receive pong from redis slave")
	}

	return &Cache{
		Write: write,
		Read:  read,
	}, nil
}

func InitializeCacheTest() (*redis.Client, error) {
	mr, err := miniredis.Run()
	if err != nil {
		return nil, err
	}
	rdb := redis.NewClient(&redis.Options{Addr: mr.Addr()})

	return rdb, nil
}

func (redis *Cache) ClearCaches() error {
	if err := redis.Write.FlushDB(context.TODO()).Err(); err != nil {
		return err
	}

	return nil
}

func (redis *Cache) Close() error {
	if err := redis.Read.Close(); err != nil {
		return err
	}

	if err := redis.Write.Close(); err != nil {
		return err
	}

	return nil
}
