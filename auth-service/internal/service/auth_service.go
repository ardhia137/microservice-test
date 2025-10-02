package service

import (
	"context"
	"encoding/json"
	"errors"
	"github.com/redis/go-redis/v9"
	"golang.org/x/crypto/bcrypt"
	"microservice-test/auth-service/internal/model"
	"microservice-test/auth-service/internal/repo"
	"github.com/streadway/amqp"  
	jwtc "microservice-test/pkg/common/jwt"
	rmq "microservice-test/pkg/common/rabbitmq"
	"time"
)

type AuthService struct {
	Repo       repo.UserRepo
	JWTSecret  string
	JWTExpMin  int64
	Redis      *redis.Client
	RMQ       *amqp.Channel 
}

type RabbitChannel interface {
	Publish(exchange, key string, mandatory, immediate bool, msg []byte) error
}
func (a *AuthService) Register(ctx context.Context, email, name, pass string) (*model.User, error) {
    if _, err := a.Repo.FindByEmail(ctx, email); err == nil {
        return nil, errors.New("email already used")
    }
    hash, _ := bcrypt.GenerateFromPassword([]byte(pass), bcrypt.DefaultCost)
    u := &model.User{Email: email, Name: name, PasswordHash: string(hash), Roles: []string{"user"}}
    if err := a.Repo.Create(ctx, u); err != nil {
        return nil, err
    }

    // publish event
    evt := map[string]any{"id": u.ID, "email": u.Email, "name": u.Name}
    b, _ := json.Marshal(evt)
    if err := rmq.Publish(a.RMQ, "user.registered", b); err != nil {
        // TODO: log error (tidak fatal untuk flow register)
    }

    return u, nil
}


func (a *AuthService) Login(ctx context.Context, email, pass string) (string, string, error) {
	u, err := a.Repo.FindByEmail(ctx, email)
	if err != nil {
		return "", "", errors.New("invalid credentials")
	}
	if bcrypt.CompareHashAndPassword([]byte(u.PasswordHash), []byte(pass)) != nil {
		return "", "", errors.New("invalid credentials")
	}
	jti := u.ID + ":" + time.Now().Format(time.RFC3339Nano)
	token, err := jwtc.Sign(a.JWTSecret, u.ID, u.Roles, a.JWTExpMin, jti)
	if err != nil {
		return "", "", err
	}
	// simple refresh token (demo): store in Redis
	refresh := "r:" + jti
	a.Redis.Set(ctx, refresh, u.ID, time.Duration(a.JWTExpMin)*time.Minute*24)
	return token, refresh, nil
}

func (a *AuthService) Logout(ctx context.Context, jti string, ttl time.Duration) error {
	// blacklist JTI for remaining TTL
	return a.Redis.Set(ctx, "bl:"+jti, "1", ttl).Err()
}

// helper to check blacklist
func (a *AuthService) IsBlacklisted(ctx context.Context, jti string) bool {
	_, err := a.Redis.Get(ctx, "bl:"+jti).Result()
	return err == nil
}

