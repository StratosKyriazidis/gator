package config

import "context"

func HandlerReset(s *State, cmd Command) error {
	if err := s.Db.DeleteUsers(context.Background()); err != nil {
		return err
	}
	return nil
}
