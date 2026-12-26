package main

import (
	"fmt"
	"gopkg.in/yaml.v2"
)

func demoYAML() {
	var out map[string]string
	err := yaml.Unmarshal([]byte("env: demo"), &out)
	fmt.Println(out, err)
}