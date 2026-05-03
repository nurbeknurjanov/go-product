package log

import "github.com/sirupsen/logrus"

type LogLevel string

const (
	DebugLevel LogLevel = "debug"
	InfoLevel  LogLevel = "info"
	WarnLevel  LogLevel = "warn"
	ErrorLevel LogLevel = "error"
)

type Config struct {
	Level  LogLevel `env:"LEVEL" envDefault:"debug"`
	Format string   `env:"FORMAT" envDefault:"json"`
}

func NewLogger(conf Config) *logrus.Entry {
	logger := logrus.New()

	switch conf.Level {
	case DebugLevel:
		logger.SetLevel(logrus.DebugLevel)
	case InfoLevel:
		logger.SetLevel(logrus.InfoLevel)
	case WarnLevel:
		logger.SetLevel(logrus.WarnLevel)
	case ErrorLevel:
		logger.SetLevel(logrus.ErrorLevel)
	default:
		logger.SetLevel(logrus.DebugLevel)
	}

	if conf.Format == "text" {
		logger.SetFormatter(&logrus.TextFormatter{
			FullTimestamp:   true,
			TimestampFormat: "2006-01-02 15:04:05",
			ForceColors:     true,
		})
	} else {
		logger.SetFormatter(&logrus.JSONFormatter{
			TimestampFormat: "2006-01-02 15:04:05",
		})
	}

	logrus.SetLevel(logger.Level)
	logrus.SetFormatter(logger.Formatter)

	return logrus.NewEntry(logger)
}

/*
logrus.Println("Hey", 1)
logrus.Info("Hey", 1)
logrus.Warning("Hey", 1)
logrus.Error("Hey", 1)

log.Debug("Debug")
log.Info("INFO")
log.Warning("Warning")
*/
