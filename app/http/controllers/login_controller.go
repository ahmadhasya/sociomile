package controllers

import (
	"sociomile/app/facades"
	"sociomile/app/models"

	"github.com/goravel/framework/contracts/http"
)

type LoginController struct {
	// Dependent services
}

func NewLoginController() *LoginController {
	return &LoginController{
		// Inject services
	}
}

func (r *LoginController) Login(ctx http.Context) http.Response {
	email := ctx.Request().Input("email")
	password := ctx.Request().Input("password")

	var user models.User

	err := facades.Orm().Query().Where("email", email).FindOrFail(&user)

	if err != nil {
		return ctx.Response().Status(401).Json(http.Json{
			"message": "Unauthorized",
		})
	}

	granted := facades.Hash().Check(password, user.Password)

	if !granted {
		return ctx.Response().Status(401).Json(http.Json{
			"message": "Unauthorized",
		})
	}

	token, err := facades.Auth(ctx).Login(&user)

	if err != nil {
		return ctx.Response().Status(500).Json(http.Json{
			"message": "Token creation failed",
		})
	}

	return ctx.Response().Success().Json(map[string]any{
		"token": token,
	})
}

func (r *LoginController) Self(ctx http.Context) http.Response {
	token := ctx.Request().Header("Authorization")

	payload, err := facades.Auth(ctx).Parse(token)

	if err != nil {
		return ctx.Response().Status(401).Json(http.Json{
			"message": "Unauthorized",
		})
	}

	var user models.User
	err = facades.Orm().Query().Where("id", payload.Key).FirstOrFail(&user)

	if err != nil {
		return ctx.Response().Status(401).Json(http.Json{
			"message": "Unauthorized",
		})
	}

	return ctx.Response().Status(200).Json(http.Json{
		"id":    user.ID,
		"email": user.Email,
		"role":  user.Role,
	})
}
