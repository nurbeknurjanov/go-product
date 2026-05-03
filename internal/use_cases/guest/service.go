package guest

import (
	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/nurbeknurjanov/go-product/pkg/kafka"
	"github.com/nurbeknurjanov/go-product/pkg/smtp"
	"github.com/sirupsen/logrus"
)

type GuestService struct {
	userRepo   IUserRepository
	mailer     *smtp.Mailer
	logger     *logrus.Entry
	Producer   *kafka.Producer
	ClickHouse clickhouse.Conn
}

func NewGuestService(params Params) *GuestService {
	return &GuestService{
		userRepo:   params.UserRepo,
		mailer:     params.Mailer,
		logger:     params.Logger,
		Producer:   params.Producer,
		ClickHouse: params.ClickHouse,
	}
}
