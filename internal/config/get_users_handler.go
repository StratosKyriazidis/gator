package config

import (
	"context"
	"fmt"
)

func HandlerGetUsers(s *State, cmd Command) error {
	users, err := s.Db.GetUsers(context.Background())
	if err != nil {
		return err
	}
	for _, u := range users {
		if s.Cfg.CurrentUserName == u.Name {
			fmt.Printf("* %s (current)", u.Name)
			continue
		}
		fmt.Printf("* %s", u.Name)
	}
	return nil
}
