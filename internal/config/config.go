package config

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

type Project struct {
	Name      string            `json:"name"`
	Source    string            `json:"source,omitempty"`
	Branch    string            `json:"branch,omitempty"`
	DistPath  string            `json:"dist_path"`
	Endpoint  string            `json:"endpoint,omitempty"`
	IndexFile string            `json:"index_file,omitempty"`
	Spa       bool              `json:"spa,omitempty"`
	Headers   map[string]string `json:"headers,omitempty"`
}

type Config struct {
	Schema        string            `json:"$schema,omitempty"`
	GlobalHeaders map[string]string `json:"global_headers,omitempty"`
	Projects      []Project         `json:"projects"`
}

func Load(path string) (*Config, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("read config: %w", err)
	}
	var cfg Config
	if err := json.Unmarshal(b, &cfg); err != nil {
		return nil, fmt.Errorf("parse config: %w", err)
	}

	// normalize endpoints: ensure leading slash and no trailing slash
	for i := range cfg.Projects {
		p := &cfg.Projects[i]
		if p.Endpoint == "" || p.Endpoint == "/" {
			p.Endpoint = ""
		} else {
			if !strings.HasPrefix(p.Endpoint, "/") {
				p.Endpoint = "/" + p.Endpoint
			}
			p.Endpoint = strings.TrimRight(p.Endpoint, "/")
		}
		if p.IndexFile == "" {
			p.IndexFile = "index.html"
		}
		if p.DistPath == "" {
			p.DistPath = "dist"
		}
	}

	return &cfg, nil
}
