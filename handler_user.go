package main

import "fmt"

func handlerLogin(s *state, cmd command) error {
	if len(cmd.args) > 1 {
		return fmt.Errorf("Login expect only one argument")
	}
	if len(cmd.args) == 0 {
		return fmt.Errorf("Username is required")
	}

	err := s.cfg.SetUser(cmd.args[0])
	if err != nil {
		return err
	}

	fmt.Println("Login is sccussful")
	return nil
}