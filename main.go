package main

import (
	"fmt"

	"github.com/AbdullahOmar20/gator/internal/config"
)

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Printf("Error reading config file, %s", err)
		return
	}

	err = cfg.SetUser("abdullah")
	if err != nil {
		fmt.Printf("Error setting user, %s", err)
		return
	}

	cfg, err = config.Read()
	fmt.Printf("DbUrl: %s, CurrentUserName: %s\n", cfg.DbUrl, cfg.CurrentUserName)
}