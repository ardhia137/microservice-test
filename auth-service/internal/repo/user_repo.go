package repo

import (
	"context"
	"github.com/google/uuid"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
	"microservice-test/auth-service/internal/model"
	"time"
)

type UserRepo interface {
	Create(ctx context.Context, u *model.User) error
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	FindByID(ctx context.Context, id string) (*model.User, error)
}

type userRepo struct{ col *mongo.Collection }

func NewUserRepo(db *mongo.Database) UserRepo { return &userRepo{col: db.Collection("users")} }

func (r *userRepo) Create(ctx context.Context, u *model.User) error {
	u.ID = uuid.NewString()
	now := time.Now()
	u.CreatedAt, u.UpdatedAt = now, now
	_, err := r.col.InsertOne(ctx, u)
	return err
}

func (r *userRepo) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	res := r.col.FindOne(ctx, bson.M{"email": email})
	if res.Err() != nil {
		return nil, res.Err()
	}
	var u model.User
	if err := res.Decode(&u); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *userRepo) FindByID(ctx context.Context, id string) (*model.User, error) {
	res := r.col.FindOne(ctx, bson.M{"_id": id}, &options.FindOneOptions{})
	if res.Err() != nil {
		return nil, res.Err()
	}
	var u model.User
	if err := res.Decode(&u); err != nil {
		return nil, err
	}
	return &u, nil
}
