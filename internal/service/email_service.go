package service

import (
	"fmt"

	"github.com/apipatb/go-clean-atigetech/pkg/logger"
)

// EmailService handles email operations
type EmailService struct {
	logger logger.Logger
	from   string
}

// NewEmailService creates a new email service
func NewEmailService(logger logger.Logger) *EmailService {
	return &EmailService{
		logger: logger,
		from:   "noreply@atigetech.com",
	}
}

// SendWelcomeEmail sends a welcome email to a new user
func (s *EmailService) SendWelcomeEmail(email, name string) error {
	subject := "Welcome to Go Clean Architecture"
	body := fmt.Sprintf("Hello %s,\n\nWelcome to our application!\n\nBest regards,\nAtigetech Team", name)

	return s.sendEmail(email, subject, body)
}

// SendNotificationEmail sends a notification email
func (s *EmailService) SendNotificationEmail(email, subject, message string) error {
	return s.sendEmail(email, subject, message)
}

// sendEmail is the internal method that sends an email
func (s *EmailService) sendEmail(to, subject, body string) error {
	// In a real application, this would send an actual email
	// For now, we'll just log it
	s.logger.Info(
		"Sending email from=%s to=%s subject=%s",
		s.from, to, subject,
	)

	// Simulate email sending
	if to == "" {
		return fmt.Errorf("invalid email address")
	}

	s.logger.Info("Email sent successfully to %s", to)
	return nil
}
