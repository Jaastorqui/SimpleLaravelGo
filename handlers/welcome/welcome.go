package welcome

import (
	laravel "go.laravel.com"
	"go.laravel.com/inertia"
	"go.laravel.com/web"

	"app/models"
)

func Show(r *web.Request) *web.Response {
	var signedInName string
	if user := models.CurrentUser(r); user != nil {
		signedInName = user.Name
	}
	return inertia.Render("Welcome", inertia.Props{
		"laravelVersion": laravel.Version,
		"signedInName":   signedInName,
	})
}
