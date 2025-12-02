package main

import (
	"fmt"
	"os"
	"path/filepath"

	"github.com/goccy/go-yaml"
)

func ReadAudioFromYaml() (map[string]string, error) {
	wd, err := os.Getwd()
	if err != nil {
		fmt.Printf("error getting current directory")
		return nil, err
	}
	path := filepath.Join(wd, "../sound.conf.yaml")
	yamlFile, err := os.ReadFile(path)
	if err != nil {
		fmt.Printf("failed reading file: %v\n", err)
		return nil, err
	}
	var yamlContent map[string]string
	if err := yaml.Unmarshal(yamlFile, &yamlContent); err != nil {
		fmt.Printf("Error unmarshalling contents: %v\n", err)
		return nil, err
	}
	return yamlContent, nil
}
