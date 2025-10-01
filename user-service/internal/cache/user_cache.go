package cache

import (
	"context"
	"encoding/json"
	"github.com/redis/go-redis/v9"
	"microservice-test/user-service/internal/model"
	"time"
)

type UserCache struct{ R *redis.Client }

func (c *UserCache) key(id string) string { return "user:" + id }

func (c *UserCache) Get(ctx context.Context, id string) (*model.User, error) {
	b, err := c.R.Get(ctx, c.key(id)).Bytes()
	if err != nil {
		return nil, err
	}
	var u model.User
	if err := json.Unmarshal(b, &u); err != nil {
		return nil, err
	}
	return &u, nil
}

func (c *UserCache) Set(ctx context.Context, u *model.User) error {
	b, _ := json.Marshal(u)
	return c.R.Set(ctx, c.key(u.ID), b, 10*time.Minute).Err()
}

func (c *UserCache) Del(ctx context.Context, id string) error {
	return c.R.Del(ctx, c.key(id)).Err()
}
