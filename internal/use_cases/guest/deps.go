package guest

import (
	"context"
	"github.com/ClickHouse/clickhouse-go/v2"
	"github.com/nurbeknurjanov/go-product/internal/adapters/user"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/kafka"
	"github.com/nurbeknurjanov/go-product/pkg/smtp"
	"github.com/sirupsen/logrus"
)

type Params struct {
	UserRepo   IUserRepository
	Mailer     *smtp.Mailer
	Logger     *logrus.Entry
	Producer   *kafka.Producer
	ClickHouse clickhouse.Conn
}

type IUserRepository interface {
	FindOne(ctx context.Context, f *user.UserFilter) (*domains.User, error)
	Create(ctx context.Context, i *user.UserInput) (*domains.User, error)
}
