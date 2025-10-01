package main

import (
	"context"
	"github.com/gin-gonic/gin"
	"log"
	"microservice-test/pkg/common/config"
	"microservice-test/pkg/common/logger"
	mg "microservice-test/pkg/common/mongo"
	rmq "microservice-test/pkg/common/rabbitmq"
	rd "microservice-test/pkg/common/redis"

	"microservice-test/user-service/internal/cache"
	uh "microservice-test/user-service/internal/http"
	"microservice-test/user-service/internal/repo"
	"microservice-test/user-service/internal/service"
)

func main() {
	cfg := config.New()
	logger.Init(cfg.AppName)

	ctx := context.Background()
	client, err := mg.Connect(ctx, cfg.MongoURI)
	if err != nil {
		log.Fatal(err)
	}
	db := client.Database(cfg.MongoDB)
	redis := rd.New(cfg.RedisAddr)

	rmqCli, err := rmq.New(cfg.RabbitURL)
	if err != nil {
		log.Fatal(err)
	}
	ch, _ := rmqCli.Channel()
	_ = rmq.DeclareUserExchange(ch)

	repository := repo.NewUserRepo(db)
	cache := &cache.UserCache{R: redis}
	svc := &service.UserService{Repo: repository, Cache: cache}

	// consumer start
	// _ = (&broker.Consumer{Svc: svc, Ch: ch}).Start()

	r := gin.Default()
	// Swagger
	// r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	h := &uh.Handler{Svc: svc}
	r.GET("/users", h.List)
	r.GET("/users/:id", h.Get)
	r.POST("/users", h.Create)
	r.PUT("/users/:id", h.Update)
	r.DELETE("/users/:id", h.Delete)

	if err := r.Run(":" + cfg.HTTPPort); err != nil {
		log.Fatal(err)
	}
}
