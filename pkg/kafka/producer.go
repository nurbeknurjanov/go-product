package kafka

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	//"github.com/segmentio/kafka-go"
)

const (
	flushTimeout = 10000
)

var errUnknownType = errors.New("Unknown event type")

type Producer struct {
	producer *kafka.Producer
}

func NewProducer(addrs []string) (*Producer, error) {
	config := &kafka.ConfigMap{
		"bootstrap.servers": strings.Join(addrs, ","),
		//"acks":              "0",
		"acks": "1",
		//"acks":              "all", or "-1"
	}
	p, err := kafka.NewProducer(config)
	if err != nil {
		return nil, fmt.Errorf("create producer: %w", err)
	}
	return &Producer{producer: p}, nil
}

func (p *Producer) Produce(messageText, topic, key string) error {
	message := &kafka.Message{
		TopicPartition: kafka.TopicPartition{
			Topic:     &topic,
			Partition: kafka.PartitionAny,
		},
		Value:     []byte(messageText),
		Key:       []byte(key),
		Timestamp: time.Now(),
		//Headers:   []kafka.Header{},
	}

	eventAny := make(chan kafka.Event)
	if err := p.producer.Produce(message, eventAny); err != nil {
		return fmt.Errorf("send message from producer: %w", err)
	}
	e := <-eventAny
	switch eventError := e.(type) {
	case *kafka.Message:
		return nil
	case kafka.Error:
		return eventError
	default:
		return errUnknownType
	}
}

func (p *Producer) Close() {
	p.producer.Flush(flushTimeout)
	p.producer.Close()
}
