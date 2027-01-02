//go:build js

package notifications

import (
	"context"
	"errors"

	"github.com/wailsapp/wails/v3/pkg/application"
)

var errNotInBrowser = errors.New("notifications are not available in the browser")

type jsNotifier struct{}

// New creates a notifications service. In a web page, its methods return an error.
func New() *NotificationService {
	notificationServiceOnce.Do(func() {
		NotificationService_ = &NotificationService{impl: jsNotifier{}}
	})
	return NotificationService_
}

func (jsNotifier) Startup(context.Context, application.ServiceOptions) error { return nil }
func (jsNotifier) Shutdown() error                                           { return nil }
func (jsNotifier) RequestNotificationAuthorization() (bool, error)           { return false, errNotInBrowser }
func (jsNotifier) CheckNotificationAuthorization() (bool, error)             { return false, errNotInBrowser }
func (jsNotifier) SendNotification(NotificationOptions) error                { return errNotInBrowser }
func (jsNotifier) SendNotificationWithActions(NotificationOptions) error     { return errNotInBrowser }
func (jsNotifier) UpdateNotification(NotificationOptions) error              { return errNotInBrowser }
func (jsNotifier) RegisterNotificationCategory(NotificationCategory) error   { return errNotInBrowser }
func (jsNotifier) RemoveNotificationCategory(string) error                   { return errNotInBrowser }
func (jsNotifier) RemoveAllPendingNotifications() error                      { return errNotInBrowser }
func (jsNotifier) RemovePendingNotification(string) error                    { return errNotInBrowser }
func (jsNotifier) RemoveAllDeliveredNotifications() error                    { return errNotInBrowser }
func (jsNotifier) RemoveDeliveredNotification(string) error                  { return errNotInBrowser }
func (jsNotifier) RemoveNotification(string) error                           { return errNotInBrowser }
