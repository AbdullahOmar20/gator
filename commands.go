package main

import "fmt"

type command struct {
	name string
	args []string
}

type commands struct {
	commandsMap map[string]func(*state, command) error
}

func (c *commands) run(s *state, cmd command) error {
	if command, exists := c.commandsMap[cmd.name]; exists {
		err := command(s, cmd)
		if err != nil {
			return err
		}
	} else{
		return fmt.Errorf("Command not found: %s", cmd.name)
	}

	return nil
}

func (c *commands) register(name string, f func(*state, command) error){
	c.commandsMap[name] = f
}