package kafka

import (
	"context"
	"errors"
	"fmt"
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/nurbeknurjanov/go-product/pkg/helpers"
	"github.com/sirupsen/logrus"
	"strings"
	"sync/atomic"
	"time"
)

const (
	sessionTimeout  = 10000 //ms
	shutdownTimeout = 10 * time.Second
)

type Handler interface {
	HandleMessage(message []byte, partition int32, offset kafka.Offset) error
}

type Consumer struct {
	consumer  *kafka.Consumer
	logger    *logrus.Entry
	handler   Handler
	addresses []string
	stop      atomic.Bool
}

type Params struct {
	Handler       Handler
	Logger        *logrus.Entry
	Addresses     []string
	Topic         string
	ConsumerGroup string
}

// создает только одного потребителя в группе consumerGroup
func NewConsumer(params Params) (*Consumer, error) {
	config := &kafka.ConfigMap{
		"bootstrap.servers":        strings.Join(params.Addresses, ","),
		"group.id":                 params.ConsumerGroup,
		"session.timeout.ms":       sessionTimeout,
		"enable.auto.offset.store": false,
		"enable.auto.commit":       false,
		"auto.commit.interval.ms":  5000,
		"auto.offset.reset":        "earliest",
	}

	c, err := kafka.NewConsumer(config)
	if err != nil {
		return nil, fmt.Errorf("create consumer: %w", err)
	}

	if err := c.Subscribe(params.Topic, nil); err != nil {
		return nil, fmt.Errorf("subscribe consumer to topic: %w", err)
	}

	return &Consumer{
		consumer:  c,
		handler:   params.Handler,
		logger:    params.Logger,
		addresses: params.Addresses,
	}, nil
}

func (c *Consumer) Start(stopContextFromOutside context.Context) error {
	addresses := helpers.Map(c.addresses, func(address string) string {
		return "http://" + address
	})
	c.logger.Info("start consumer on " + strings.Join(addresses, " "))

loop:
	for {
		if c.stop.Load() {
			break
		}

		select {
		case <-stopContextFromOutside.Done():
			break loop
		default:
			message, err := c.consumer.ReadMessage(500 * time.Millisecond)
			if err != nil {
				if kafkaErr, ok := err.(kafka.Error); ok && kafkaErr.Code() == kafka.ErrTimedOut {
					continue
				}
				return fmt.Errorf("consumer read message: %w", err)
			}
			if message == nil {
				continue
			}

			err = c.handler.HandleMessage(message.Value, message.TopicPartition.Partition, message.TopicPartition.Offset)
			if err != nil {
				/*
					switch e := err.(type) {
							case *BusinessError:
								c.logger.Warn("business error: ", e)
								continue // ок, пропускаем сообщение, продолжаем
							default:
								return fmt.Errorf("fatal error handling message: %w", err)
							}
				*/
				c.logger.Error(fmt.Errorf("consumer handle message: %w", err))
				continue
			}

			if _, err = c.consumer.StoreMessage(message); err != nil {
				c.logger.Error(fmt.Errorf("error store message: %w", err))
				continue
			}

			if string(message.Value) == "hello world 4" {
			}
		}

	}

	if stopContextFromOutside.Err() != nil {
		if err := stopContextFromOutside.Err(); err != nil && errors.Is(err, context.Canceled) {
			return nil
		}
		return fmt.Errorf("consumer stop reason: %w", stopContextFromOutside.Err())
	}
	return nil
}
func (c *Consumer) Stop() error {
	ctx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
	defer cancel()

	addresses := helpers.Map(c.addresses, func(address string) string {
		return "http://" + address
	})
	c.logger.Info("stop consumer on " + strings.Join(addresses, " "))
	c.stop.Store(true)

	done := make(chan error, 1)
	go func() {
		if _, err := c.consumer.Commit(); err != nil {
			if kafkaErr, ok := err.(kafka.Error); !ok || kafkaErr.Code() != kafka.ErrNoOffset {
				select {
				case done <- fmt.Errorf("consumer comit messages: %w", err):
				case <-ctx.Done():
				}
				return
			}
		}
		c.logger.Infof("consumer successfully committed the messages")

		if err := c.consumer.Close(); err != nil {
			select {
			case done <- fmt.Errorf("consumer close: %w", err):
			case <-ctx.Done():
			}
			return
		}

		select {
		case done <- nil: //мы не будем писать, если никто не слушает, чтоб эта горутина не была зомби вечной
		//хотя можно этого и не делать <-ctx.Done(), потому что канал буферизирован на 1, и поэтому зависания не будет
		//даже если никто не слушает, а вот если был бы done не буферный, тогда да
		case <-ctx.Done():
		}
	}()

	select {
	case <-ctx.Done():
		return fmt.Errorf("consumer shutdown timeout: %w", ctx.Err()) //первая горутина не прекращается,
		//она продолжает выполнятся завершая процессы, но мы ее не ждем, назвав причину через ctx.Err() почему не ждем
	case err := <-done:
		if err != nil {
			return fmt.Errorf("consumer shutdown: %w", err)
		}
		return nil
	}
}
