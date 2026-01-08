package utils

import (
	"context"
	"os"
	"time"

	"github.com/mailgun/mailgun-go/v4"
)

// SendEmail sends an email with an optional attachment.
func SendEmail(to, subject, body string, attachmentPath string) error {
	loadEnvironment()

	domain := os.Getenv("MAILGUN_DOMAIN")
	apiKey := os.Getenv("MAILGUN_API_KEY")
	sender := "no-reply@atomiumai.com" // Replace with your email

	mg := mailgun.NewMailgun(domain, apiKey)
	message := mg.NewMessage(sender, subject, body, to)

	// Add the attachment if provided
	if attachmentPath != "" {
		message.AddAttachment(attachmentPath)
	}

	// Set a timeout for the request
	ctx, cancel := context.WithTimeout(context.Background(), time.Second*10)
	defer cancel()

	_, _, err := mg.Send(ctx, message)
	return err
}
