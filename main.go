package main

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"math/rand"
	"net/http"
	"os"
	"time"
)

type Config struct {
	Port int    `json:"port"`
	PIN  string `json:"pin"`
}

func main() {
	// Load or create config
	configPath := "phonetool.json"
	config := Config{Port: 8765, PIN: fmt.Sprintf("%04d", rand.Intn(10000))}

	if _, err := os.Stat(configPath); os.IsNotExist(err) {
		data, _ := json.MarshalIndent(config, "", "  ")
		ioutil.WriteFile(configPath, data, 0644)
	} else {
		data, _ := ioutil.ReadFile(configPath)
		json.Unmarshal(data, &config)
	}

	fmt.Printf("PhoneTool starting on :%d\n", config.Port)
	fmt.Printf("PIN: %s\n", config.PIN)

	// Server logic will go here
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		fmt.Fprintf(w, "PhoneTool Server Running")
	})

	log.Fatal(http.ListenAndServe(fmt.Sprintf(":%d", config.Port), nil))
}
