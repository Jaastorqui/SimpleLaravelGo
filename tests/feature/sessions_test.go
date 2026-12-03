package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/queuetest"

	"app/tests"
)

func TestSeededAdminCanSignInAndOut(t *testing.T) {
	client := tests.New(t)
	queuetest.New(client)

	client.Get("/login").AssertOK().AssertInertia("Login").AssertProp("prefillTestLogin", true)
	client.Post("/logout", nil).AssertRedirect("/login")

	client.Post("/login", url.Values{"username": {"admin"}, "password": {"password"}}).
		AssertRedirect("/hours").AssertInertia("WorkHours")
	client.Get("/login").AssertRedirect("/hours")
	client.Get("/").AssertRedirect("/hours").AssertInertia("WorkHours")

	client.Post("/logout", nil).AssertRedirect("/login").AssertInertia("Login")
	client.Get("/").AssertInertia("Login")
}

func TestProductionLoginPrefillsOnlyOnTheDemoURL(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{
		"APP_ENV": "production",
		"APP_URL": "http://example.com",
	}))

	client.Get("/login").AssertOK().AssertInertia("Login").AssertProp("prefillTestLogin", false)
	client.Get("/login?demo=1").AssertOK().AssertInertia("Login").AssertProp("prefillTestLogin", true)
}

func TestLoginRejectsInvalidCredentials(t *testing.T) {
	client := tests.New(t)

	client.From("/login").Post("/login", nil).
		AssertRedirectBackWithErrors("username", "password")
	client.From("/login").Post("/login", url.Values{"username": {"admin"}, "password": {"wrong"}}).
		AssertRedirectBackWithErrors("username")
	client.Get("/").AssertInertia("Login")
}
