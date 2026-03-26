package cmd

import (
	"encoding/json"
	"errors"
	"log"
	"os"
	"path/filepath"
)

func GetConfig() (map[string]any, error) {
	currentDir, err := os.Getwd()
	if err != nil {
		return make(map[string]any), errors.New("can't get current directory")
	}

	fileName := "cobra-config.json"
	configMap := make(map[string]any)

	filePath := filepath.Join(currentDir, fileName)
	if _, err := os.Stat(filePath); err == nil {

		config, _ := os.ReadFile(filePath)

		var configData any
		if err := json.Unmarshal(config, &configData); err != nil {
			return make(map[string]any), errors.New("failed to read config file")
		}

		m, ok := configData.(map[string]any)
		if !ok {
			log.Fatal("Failed to convert config to maps")
		}

		configMap = m

	}

	return configMap, nil
}
