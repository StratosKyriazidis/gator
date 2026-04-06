package config

import (
	"context"
	"fmt"
)

func HandlerLogin(s *State, cmd Command) error {
	if len(cmd.Args) != 1 {
		return fmt.Errorf("usage: %v <name>", cmd.Name)
	}
	if _, err := s.Db.GetUser(context.Background(), cmd.Args[0]); err != nil {
		return err
	}
	if err := s.Cfg.SetUser(cmd.Args[0]); err != nil {
		return err
	}
	fmt.Printf("User has been set to %s\n", cmd.Args[0])
	return nil
}
