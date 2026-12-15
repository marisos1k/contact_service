package rediscache

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"cards_service/contact-service/internal/models"
	"github.com/redis/go-redis/v9"
)

type ContactCache struct {
	client *redis.Client
	ttl    time.Duration
}

func NewContactCache(addr string, ttl time.Duration) *ContactCache {
	client := redis.NewClient(&redis.Options{
		Addr:          addr,
		MaxRetries:    -1,
		DialTimeout:   300 * time.Millisecond,
		ReadTimeout:   300 * time.Millisecond,
		WriteTimeout:  300 * time.Millisecond,
		DialerRetries: 1,
	})
	return &ContactCache{client: client, ttl: ttl}
}

func key(id int64) string {
	return fmt.Sprintf("contact:%d", id)
}

func (c *ContactCache) Get(ctx context.Context, id int64) (*models.Contact, error) {
	data, err := c.client.Get(ctx, key(id)).Bytes()
	if err == redis.Nil {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}

	var contact models.Contact
	if err := json.Unmarshal(data, &contact); err != nil {
		return nil, err
	}
	if contact.ID != id {
		return nil, fmt.Errorf("неверный ID контакта в кэше")
	}
	return &contact, nil
}

func (c *ContactCache) Set(ctx context.Context, contact *models.Contact) error {
	data, err := json.Marshal(contact)
	if err != nil {
		return err
	}
	return c.client.Set(ctx, key(contact.ID), data, c.ttl).Err()
}

func (c *ContactCache) Delete(ctx context.Context, id int64) error {
	return c.client.Del(ctx, key(id)).Err()
}

func (c *ContactCache) Close() error {
	return c.client.Close()
}
