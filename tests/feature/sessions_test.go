package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/queuetest"

	"app/tests"
)

func TestSeededAdminCanSignInAndOut(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)

	client.Get("/login").AssertOK().AssertInertia("Login")
	client.Post("/logout", nil).AssertRedirect("/login")

	client.Post("/login", url.Values{"username": {"admin"}, "password": {"password"}}).
		AssertRedirect("/hours").AssertInertia("WorkHours")
	client.Get("/login").AssertRedirect("/hours")
	client.Get("/").AssertRedirect("/hours").AssertInertia("WorkHours")

	client.Post("/logout", nil).AssertRedirect("/login").AssertInertia("Login")
	client.Get("/").AssertInertia("Login")
}

func TestLoginRejectsInvalidCredentials(t *testing.T) {
	client := tests.New(t)

	client.From("/login").Post("/login", nil).
		AssertRedirectBackWithErrors("username", "password")
	client.From("/login").Post("/login", url.Values{"username": {"admin"}, "password": {"wrong"}}).
		AssertRedirectBackWithErrors("username")
	client.Get("/").AssertInertia("Login")
}
