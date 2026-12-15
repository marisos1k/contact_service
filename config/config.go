package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

type RedisConfig struct {
	Address    string `yaml:"address"`
	TTLMinutes int    `yaml:"ttl_minutes"`
}

type Config struct {
	Redis                  RedisConfig            `yaml:"redis"`
	Database               DatabaseConfig         `yaml:"database"`
	Kafka                  KafkaConfig            `yaml:"kafka"`
	ContactServiceSettings ContactServiceSettings `yaml:"ContactServiceSettings"`
}

type DatabaseConfig struct {
	Host     string `yaml:"host"`
	Port     int    `yaml:"port"`
	Username string `yaml:"username"`
	Password string `yaml:"password"`
	DBName   string `yaml:"name"`
	SSLMode  string `yaml:"ssl_mode"`
}

type KafkaConfig struct {
	Host string `yaml:"host"`
	Port int    `yaml:"port"`

	ContactInfoUpsertTopicName string `yaml:"contact_info_upsert_topic_name"`
	ContactInfoEventTopicName  string `yaml:"contact_info_event_topic_name"`
}

type ContactServiceSettings struct {
	MinNameLen int `yaml:"minNameLen"`
	MaxNameLen int `yaml:"maxNameLen"`
}

func LoadConfig(filename string) (*Config, error) {
	if filename == "" {
		filename = "config.yaml"
	}

	data, err := os.ReadFile(filename)
	if err != nil {
		return nil, fmt.Errorf(
			"не удалось прочитать файл %w", err,
		)
	}
	var config Config

	err = yaml.Unmarshal(data, &config) // по сути преобразуенм из ямль в структуру
	if err != nil {
		return nil, fmt.Errorf(
			"не удалось открыть yaml %w", err,
		)
	}

	if config.Redis.Address == "" {
		config.Redis.Address = "127.0.0.1:6379"
	}
	if config.Redis.TTLMinutes <= 0 {
		config.Redis.TTLMinutes = 10
	}
	return &config, nil
}
