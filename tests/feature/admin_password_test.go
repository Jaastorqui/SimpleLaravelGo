package feature_test

import (
	"net/url"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/queuetest"

	"app/models"
	"app/services"
	"app/tests"
)

func TestSeededProductionAdminCanSignIn(t *testing.T) {
	const password = "example-admin-passphrase"
	client := tests.New(t, laraveltest.Env(map[string]string{"CLOCKAPP_ADMIN_PASSWORD": password}))
	queuetest.New(client)

	// Recreate the initial account state of a migrated production database.
	if _, err := model.Query[models.User]().WhereEq("username", "admin").Delete(client.Context()); err != nil {
		t.Fatal(err)
	}

	for range 2 {
		client.Command("db:seed database --force").AssertSuccessful().AssertOutputMissing(password)
	}
	client.AssertDatabaseHas("users", db.Values{"username": "admin", "email": "admin@example.test"})
	client.AssertDatabaseMissing("users", db.Values{"username": "admin", "password": password})
	client.Post("/login", url.Values{"username": {"admin"}, "password": {password}}).AssertRedirect("/hours")

	services.From(client.Context()).AdminPassword = "replacement-admin-passphrase"
	client.Command("db:seed database --force").AssertSuccessful()
	client.Get("/hours").AssertRedirect("/login")
	client.Post("/login", url.Values{"username": {"admin"}, "password": {"replacement-admin-passphrase"}}).
		AssertRedirect("/hours")
}

func TestDatabaseSeederRequiresAnAdminPassword(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"CLOCKAPP_ADMIN_PASSWORD": ""}))

	client.Command("db:seed database --force").AssertFailed().AssertErrorOutputContains("CLOCKAPP_ADMIN_PASSWORD")
}
