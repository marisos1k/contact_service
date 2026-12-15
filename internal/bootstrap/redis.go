package bootstrap

import (
	"time"

	"cards_service/contact-service/config"
	"cards_service/contact-service/internal/rediscache"
)

func InitRedisCache(cfg *config.Config) *rediscache.ContactCache {
	return rediscache.NewContactCache(cfg.Redis.Address, time.Duration(cfg.Redis.TTLMinutes)*time.Minute)
}
