package sessions

import (
	"go.laravel.com/auth"
	"go.laravel.com/config"
	"go.laravel.com/inertia"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type login struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func (f *login) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Username, rule.Required),
		rule.Field(&f.Password, rule.Required),
	)
}

func Create(r *web.Request) *web.Response {
	query, err := r.Query[struct {
		Demo string `json:"demo"`
	}]()
	if err != nil {
		return web.Fail(err)
	}

	env := config.From(r).App.Env
	return inertia.Render("Login", inertia.Props{
		"prefillTestLogin": env == config.Local || env == config.Testing || query.Demo == "1",
	})
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[login]()
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Attempt(r, form.Username, form.Password, false); err != nil {
		return web.Fail(err)
	}
	return auth.RedirectIntended("/hours")
}

func Destroy(r *web.Request) *web.Response {
	if err := auth.Logout(r); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("login")
}
