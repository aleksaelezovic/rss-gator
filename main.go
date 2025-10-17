package main

import (
	"fmt"
	"os"
	"rss-gator/internal/config"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Printf("Error reading the config file: %v", err)
		os.Exit(1)
	}

	err = cfg.SetUser("aleksa")
	if err != nil {
		fmt.Printf("Error setting user: %v", err)
		os.Exit(1)
	}

	cfg, err = config.Read()
	if err != nil {
		fmt.Printf("Error reading the config file: %v", err)
		os.Exit(1)
	}
	fmt.Printf("%+v\n", cfg)
}
