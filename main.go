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
	s := &state{cfg: cfg}
	c := &commands{handlers: make(map[string]func(*state, command) error)}
	c.register("login", handlerLogin)

	args := os.Args[1:]
	if len(args) == 0 {
		fmt.Println("No command provided")
		os.Exit(1)
	}
	err = c.run(s, command{name: args[0], args: args[1:]})
	if err != nil {
		fmt.Printf("Error running command: %v\n", err)
		os.Exit(1)
	}
}
