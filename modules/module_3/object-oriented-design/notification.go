package oopdesign

import "fmt"

// Notifier defines the behavior required by a notification implementation.
type Notifier interface {
    // Send must accept a message and return a formatted representation
    // of the notification.
    Send(message string) string
}

// EmailNotifier represents an email notification implementation.
type EmailNotifier struct {
    // Recipient identifies the destination email address.
    Recipient string
}


func (e EmailNotifier) Send(message string) string {
    return fmt.Sprintf("Email to %s: %s", e.Recipient, message)
}

// SMSNotifier represents an SMS notification implementation.
type SMSNotifier struct {
    // PhoneNumber identifies the destination phone number.
    PhoneNumber string
}


func (s SMSNotifier) Send(message string) string {
    return fmt.Sprintf("SMS to %s: %s", s.PhoneNumber, message)
}

// NotificationService combines a notification implementation
// with the behavior needed to deliver messages.
type NotificationService struct {
    // notifier stores the notification implementation.
    // Keep this field unexported to encapsulate the implementation.
    notifier Notifier
}


func NewNotificationService(notifier Notifier) *NotificationService {
    // TODO: Construct and return the notification service.
    return &NotificationService{
		notifier: notifier,
	}
}


func (n *NotificationService) Notify(message string) string {
    return n.notifier.Send(message)
}

func (n *NotificationService) SetNotifier(notifier Notifier) {
    n.notifier = notifier
}