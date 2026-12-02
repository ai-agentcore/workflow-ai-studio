package lab

import (
	"encoding/json"
	workflow "example.com/ai-studio-sdk-lab/backend/internal/workflow"
	"fmt"
	"os"
)

type Config struct {
	Listen           string `json:"listen"`
	Region           string `json:"region"`
	Endpoint         string `json:"endpoint"`
	AccessKeyID      string `json:"accessKeyId"`
	AccessKeySecret  string `json:"accessKeySecret"`
	SecurityToken    string `json:"securityToken"`
	ExecutionRoleARN string `json:"executionRoleArn"`
	WidgetVersion    string `json:"widgetVersion"`
}

const DefaultWidgetVersion = "0.0.222"

func LoadConfig(path string) (Config, error) {
	var cfg Config
	data, err := os.ReadFile(path)
	if err != nil {
		return cfg, err
	}
	if err := json.Unmarshal(data, &cfg); err != nil {
		return cfg, fmt.Errorf("read config: %w", err)
	}
	if cfg.Listen == "" {
		cfg.Listen = "127.0.0.1:8088"
	}
	if cfg.WidgetVersion == "" {
		cfg.WidgetVersion = DefaultWidgetVersion
	}
	return cfg, nil
}

func (c Config) SDKConfig() workflow.Config {
	return workflow.Config{Region: c.Region, Endpoint: c.Endpoint, AccessKeyID: c.AccessKeyID, AccessKeySecret: c.AccessKeySecret, SecurityToken: c.SecurityToken}
}
