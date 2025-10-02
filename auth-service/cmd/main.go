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

	"github.com/swaggo/files"
	"github.com/swaggo/gin-swagger"
	ah "microservice-test/auth-service/internal/http"
	"microservice-test/auth-service/internal/repo"
	"microservice-test/auth-service/internal/service"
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
	svc := &service.AuthService{
		Repo:      repository,
		JWTSecret: cfg.JWTSecret,
		JWTExpMin: cfg.JWTExpiresMin,
		Redis:     redis,
		RMQ:       ch, // inject *amqp.Channel langsung
	}
	
	r := gin.Default()

	// Swagger
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	h := &ah.Handler{Svc: svc, Secret: cfg.JWTSecret}
	r.POST("/auth/register", h.Register)
	r.POST("/auth/login", h.Login)
	r.GET("/auth/me", h.Me)
	r.POST("/auth/logout", h.Logout)

	if err := r.Run(":" + cfg.HTTPPort); err != nil {
		log.Fatal(err)
	}
}
