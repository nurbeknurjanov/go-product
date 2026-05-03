package kafka_handler

import (
	"github.com/confluentinc/confluent-kafka-go/v2/kafka"
	"github.com/sirupsen/logrus"
)

type KafkaHandler struct {
	logger *logrus.Entry
}

type Params struct {
	Logger *logrus.Entry
}

func NewKafkaHandler(params Params) *KafkaHandler {
	return &KafkaHandler{
		logger: params.Logger,
	}
}

func (h *KafkaHandler) HandleMessage(message []byte, partition int32, offset kafka.Offset) error {
	/*if string(message) == "hello world 7" {
		return errors.New(fmt.Sprintf("%d '%s' is not handled", offset, string(message)))
	}*/

	h.logger.Infof(
		"Handled message, partition:%d offset:%d '%s'",
		partition,
		offset,
		string(message))

	return nil
}
