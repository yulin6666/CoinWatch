package cache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"coinwatch/backend/internal/model"

	"github.com/redis/go-redis/v9"
)

type Redis struct {
	client *redis.Client
}

func New(redisURL string) (*Redis, error) {
	opts, err := redis.ParseURL(redisURL)
	if err != nil {
		return nil, fmt.Errorf("parse redis url: %w", err)
	}
	client := redis.NewClient(opts)
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := client.Ping(ctx).Err(); err != nil {
		return nil, fmt.Errorf("redis ping: %w", err)
	}
	return &Redis{client: client}, nil
}

func (r *Redis) Client() *redis.Client {
	return r.client
}

// SetPrice stores the current price and rotates old price for alert comparison
func (r *Redis) SetPrice(ctx context.Context, p model.PriceUpdate) error {
	key := fmt.Sprintf("price:%s", p.Symbol)
	oldKey := fmt.Sprintf("price:old:%s", p.Symbol)

	data, err := json.Marshal(p)
	if err != nil {
		return err
	}

	// Copy current → old (ignore error if key doesn't exist yet)
	r.client.Rename(ctx, key, oldKey)

	// Always write the new price
	return r.client.Set(ctx, key, data, 10*time.Minute).Err()
}

// GetPrice retrieves a single coin price
func (r *Redis) GetPrice(ctx context.Context, symbol string) (*model.PriceUpdate, error) {
	key := fmt.Sprintf("price:%s", symbol)
	data, err := r.client.Get(ctx, key).Bytes()
	if err != nil {
		return nil, err
	}
	var p model.PriceUpdate
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// GetOldPrice retrieves the previous price for alert comparison
func (r *Redis) GetOldPrice(ctx context.Context, symbol string) (*model.PriceUpdate, error) {
	key := fmt.Sprintf("price:old:%s", symbol)
	data, err := r.client.Get(ctx, key).Bytes()
	if err != nil {
		return nil, err
	}
	var p model.PriceUpdate
	if err := json.Unmarshal(data, &p); err != nil {
		return nil, err
	}
	return &p, nil
}

// GetAllPrices retrieves all tracked coin prices
func (r *Redis) GetAllPrices(ctx context.Context, symbols []string) ([]model.PriceUpdate, error) {
	keys := make([]string, len(symbols))
	for i, s := range symbols {
		keys[i] = fmt.Sprintf("price:%s", s)
	}
	vals, err := r.client.MGet(ctx, keys...).Result()
	if err != nil {
		return nil, err
	}
	prices := make([]model.PriceUpdate, 0, len(symbols))
	for _, v := range vals {
		if v == nil {
			continue
		}
		var p model.PriceUpdate
		if err := json.Unmarshal([]byte(v.(string)), &p); err != nil {
			continue
		}
		prices = append(prices, p)
	}
	return prices, nil
}

// PushAlert appends an alert to the Redis list (capped at 200)
func (r *Redis) PushAlert(ctx context.Context, a model.Alert) error {
	data, err := json.Marshal(a)
	if err != nil {
		return err
	}
	pipe := r.client.Pipeline()
	pipe.LPush(ctx, "alert:log", data)
	pipe.LTrim(ctx, "alert:log", 0, 199)
	_, err = pipe.Exec(ctx)
	return err
}

// GetAlerts retrieves the last n alerts
func (r *Redis) GetAlerts(ctx context.Context, n int64) ([]model.Alert, error) {
	vals, err := r.client.LRange(ctx, "alert:log", 0, n-1).Result()
	if err != nil {
		return nil, err
	}
	alerts := make([]model.Alert, 0, len(vals))
	for _, v := range vals {
		var a model.Alert
		if err := json.Unmarshal([]byte(v), &a); err != nil {
			continue
		}
		alerts = append(alerts, a)
	}
	return alerts, nil
}

// SetStats stores market stats
func (r *Redis) SetStats(ctx context.Context, s model.MarketStats) error {
	data, err := json.Marshal(s)
	if err != nil {
		return err
	}
	return r.client.Set(ctx, "stats:market", data, 30*time.Second).Err()
}

// GetStats retrieves market stats
func (r *Redis) GetStats(ctx context.Context) (*model.MarketStats, error) {
	data, err := r.client.Get(ctx, "stats:market").Bytes()
	if err != nil {
		return nil, err
	}
	var s model.MarketStats
	if err := json.Unmarshal(data, &s); err != nil {
		return nil, err
	}
	return &s, nil
}

// Publish sends a message to a Redis channel
func (r *Redis) Publish(ctx context.Context, channel string, msg interface{}) error {
	data, err := json.Marshal(msg)
	if err != nil {
		return err
	}
	return r.client.Publish(ctx, channel, data).Err()
}
