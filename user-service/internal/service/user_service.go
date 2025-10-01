package service

import (
	"context"
	"errors"
	"go.mongodb.org/mongo-driver/bson"
	"microservice-test/user-service/internal/cache"
	"microservice-test/user-service/internal/model"
	"microservice-test/user-service/internal/repo"
)

type UserService struct {
	Repo  repo.UserRepo
	Cache *cache.UserCache
}

func (s *UserService) Create(ctx context.Context, u *model.User) error {
	if u.Email == "" {
		return errors.New("email required")
	}
	if u.Roles == nil {
		u.Roles = []string{"user"}
	}
	return s.Repo.Create(ctx, u)
}

func (s *UserService) Get(ctx context.Context, id string) (*model.User, error) {
	if u, err := s.Cache.Get(ctx, id); err == nil {
		return u, nil
	}
	u, err := s.Repo.Get(ctx, id)
	if err == nil {
		_ = s.Cache.Set(ctx, u)
	}
	return u, err
}

func (s *UserService) List(ctx context.Context) ([]*model.User, error) { return s.Repo.List(ctx) }

func (s *UserService) Update(ctx context.Context, id string, upd bson.M) error {
	if err := s.Repo.Update(ctx, id, upd); err != nil {
		return err
	}
	_ = s.Cache.Del(ctx, id)
	return nil
}

func (s *UserService) Delete(ctx context.Context, id string) error {
	if err := s.Repo.Delete(ctx, id); err != nil {
		return err
	}
	_ = s.Cache.Del(ctx, id)
	return nil
}
