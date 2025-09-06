package main

import (
	node2 "DistributedLab4/node"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

type Config struct {
	NodeID    string   `json:"node_id"`
	Address   string   `json:"address"`
	Neighbors []string `json:"neighbors"`
}

func loadConfig() Config {
	file, err := os.Open("config.json")
	if err != nil {
		panic(err)
	}
	defer func(file *os.File) {
		err := file.Close()
		if err != nil {
			panic(err)
		}
	}(file)

	var config Config
	decoder := json.NewDecoder(file)
	err = decoder.Decode(&config)
	if err != nil {
		panic(err)
	}
	return config
}

func main() {
	config := loadConfig()
	node := node2.NewNode(config.NodeID, config.Address, config.Neighbors)

	http.HandleFunc("/put", node.HandlePut)
	http.HandleFunc("/get", node.HandleGet)
	http.HandleFunc("/delete", node.HandleDelete)
	http.HandleFunc("/check", node.HandleCheck)

	fmt.Printf("Node %s started at %s\n", config.NodeID, config.Address)
	err := http.ListenAndServe(config.Address, nil)
	if err != nil {
		panic(err)
	}
}
