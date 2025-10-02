package rabbitmq

import (
	"github.com/streadway/amqp"
)

type Client struct{ Conn *amqp.Connection }

func New(url string) (*Client, error) {
	conn, err := amqp.Dial(url)
	if err != nil {
		return nil, err
	}
	return &Client{Conn: conn}, nil
}

func (c *Client) Channel() (*amqp.Channel, error) { return c.Conn.Channel() }

const ExchangeUser = "user.events" // topic

func DeclareUserExchange(ch *amqp.Channel) error {
	return ch.ExchangeDeclare(ExchangeUser, "topic", true, false, false, false, nil)
}

// Publish helper
func Publish(ch *amqp.Channel, routingKey string, body []byte) error {
    return ch.Publish(
        ExchangeUser,
        routingKey,
        false,
        false,
        amqp.Publishing{
            ContentType: "application/json",
            Body:        body,
        },
    )
}

