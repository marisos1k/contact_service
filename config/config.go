package config

import (
	"fmt"
	"os"

	"go.yaml.in/yaml/v4"
)

type Config struct {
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

	return &config, nil
}
