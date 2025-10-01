package broker

import (
	"context"
	"encoding/json"
	"github.com/rs/zerolog/log"
	"github.com/streadway/amqp"
	"microservice-test/user-service/internal/model"
	"microservice-test/user-service/internal/service"
)

type Consumer struct {
	Svc *service.UserService
	Ch  *amqp.Channel
}

func (c *Consumer) Start() error {
	if err := c.Ch.ExchangeDeclare("user.events", "topic", true, false, false, false, nil); err != nil {
		return err
	}
	q, err := c.Ch.QueueDeclare("user-service.registered", true, false, false, false, nil)
	if err != nil {
		return err
	}
	if err := c.Ch.QueueBind(q.Name, "user.registered", "user.events", false, nil); err != nil {
		return err
	}
	deliv, err := c.Ch.Consume(q.Name, "", true, false, false, false, nil)
	if err != nil {
		return err
	}
	go func() {
		for d := range deliv {
			var evt struct{ ID, Email, Name string }
			if err := json.Unmarshal(d.Body, &evt); err != nil {
				continue
			}
			_ = c.Svc.Create(context.Background(), &model.User{ID: evt.ID, Email: evt.Email, Name: evt.Name, Roles: []string{"user"}})
			log.Info().Msg("profile created from event")
		}
	}()
	return nil
}
