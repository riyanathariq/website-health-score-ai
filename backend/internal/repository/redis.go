package repository

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/redis/go-redis/v9"
	"github.com/website-health-score-ai/backend/internal/domain"
)

const scanKeyPrefix = "scan:"

// RedisRepository stores scan reports in Redis with TTL.
type RedisRepository struct {
	client *redis.Client
	ttl    time.Duration
}

func NewRedisRepository(url string, ttl time.Duration) (*RedisRepository, error) {
	opts, err := redis.ParseURL(url)
	if err != nil {
		return nil, fmt.Errorf("parse redis url: %w", err)
	}
	client := redis.NewClient(opts)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}
	return &RedisRepository{client: client, ttl: ttl}, nil
}

func (r *RedisRepository) Save(ctx context.Context, report *domain.ScanReport) error {
	data, err := json.Marshal(report)
	if err != nil {
		return fmt.Errorf("marshal scan report: %w", err)
	}
	key := scanKeyPrefix + report.ID
	return r.client.Set(ctx, key, data, r.ttl).Err()
}

func (r *RedisRepository) Get(ctx context.Context, id string) (*domain.ScanReport, error) {
	data, err := r.client.Get(ctx, scanKeyPrefix+id).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var report domain.ScanReport
	if err := json.Unmarshal(data, &report); err != nil {
		return nil, fmt.Errorf("unmarshal scan report: %w", err)
	}
	return &report, nil
}

func (r *RedisRepository) Close() error {
	return r.client.Close()
}
