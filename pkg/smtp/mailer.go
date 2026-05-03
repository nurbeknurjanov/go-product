package smtp

import (
	"fmt"
	validation "github.com/go-ozzo/ozzo-validation/v4"
	"net/smtp"
)

type Mailer struct {
	smtpHost     string
	smtpPort     string
	senderEmail  string
	senderName   string
	smtpPassword string
}

func (m *Mailer) SendMessage(receiverName, receiverEmail, title, body string) error {
	message := []byte(
		"From: " + m.senderName + " <" + m.senderEmail + ">\r\n" +
			"To: " + receiverName + " <" + receiverEmail + ">\r\n" +
			"Subject: " + title + "\r\n" +
			"\r\n" +
			body)

	auth := smtp.PlainAuth("", m.senderEmail, m.smtpPassword, m.smtpHost)

	if err := smtp.SendMail(m.smtpHost+":"+m.smtpPort, auth, m.senderEmail, []string{receiverEmail}, message); err != nil {
		return fmt.Errorf("mailer send message: %w", err)
	}
	return nil
}

type Config struct {
	SmtpHost     string `env:"HOST"`
	SmtpPort     string `env:"PORT"`
	SenderEmail  string `env:"SENDER_EMAIL"`
	SenderName   string `env:"SENDER_NAME"`
	SmtpPassword string `env:"PASSWORD"`
}

func (c Config) Validate() error {
	return validation.ValidateStruct(&c,
		validation.Field(&c.SmtpHost, validation.Required),
		validation.Field(&c.SmtpPort, validation.Required),
		validation.Field(&c.SenderEmail, validation.Required),
		validation.Field(&c.SenderName, validation.Required),
		validation.Field(&c.SmtpPassword, validation.Required),
	)
}

func NewMailer(params Config) *Mailer {
	return &Mailer{
		smtpHost:     params.SmtpHost,
		smtpPort:     params.SmtpPort,
		senderEmail:  params.SenderEmail,
		senderName:   params.SenderName,
		smtpPassword: params.SmtpPassword,
	}
}
