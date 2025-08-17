package config

import (
	"io/ioutil"
	"gopkg.in/yaml.v2"
)

type Config struct {
	Server ServerConfig `yaml:"server"`
	Kafka  KafkaConfig  `yaml:"kafka"`
}

type ServerConfig struct {
	Port string `yaml:"port"`
	Host string `yaml:"host"`
}

type KafkaConfig struct {
	Brokers []string `yaml:"brokers"`
	Topics  struct {
		UserEvents string `yaml:"user_events"`
	} `yaml:"topics"`
	Consumer struct {
		GroupID string `yaml:"group_id"`
	} `yaml:"consumer"`
}

func LoadConfig(path string) (*Config, error) {
	config := &Config{}
	
	// Default values
	config.Server.Host = "localhost"
	config.Server.Port = "50051"
	config.Kafka.Brokers = []string{"localhost:9092"}
	config.Kafka.Topics.UserEvents = "user-events"
	config.Kafka.Consumer.GroupID = "user-service"
	
	if path != "" {
		data, err := ioutil.ReadFile(path)
		if err != nil {
			return config, nil // Return defaults if file not found
		}
		
		err = yaml.Unmarshal(data, config)
		if err != nil {
			return nil, err
		}
	}
	
	return config, nil
}