package main

import (
	"fmt"
	"os"

	"github.com/AbdullahOmar20/gator/internal/config"
)

type state struct {
	cfg *config.Config
}

func main() {
	cfg, err := config.Read()
	if err != nil {
		fmt.Printf("Error reading config file, %s", err)
		return
	}

	s := state{
		cfg: cfg,
	}

	commands := commands{
		commandsMap: map[string]func(*state, command) error{},
	}

	commands.register("login", handlerLogin)

	inputArgs := os.Args
	if len(inputArgs) < 2 {
		fmt.Println("Not enough arguments")
		os.Exit(1)
	}
	 
	cmd := command{
		name: inputArgs[1],
		args: inputArgs[2:],
	}


	err = commands.run(&s, cmd)
	if err != nil {
		fmt.Printf("Error running the command: %s\n", err.Error())
		os.Exit(1)
	}
}