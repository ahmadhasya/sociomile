package middleware

import (
	"sociomile/app/facades"
	"sociomile/app/models"

	"github.com/goravel/framework/contracts/http"
)

func CheckAuth(role string) http.Middleware {
	return func(ctx http.Context) {
		token := ctx.Request().Header("Authorization")

		payload, err := facades.Auth(ctx).Parse(token)

		if err != nil {
			ctx.Request().AbortWithStatusJson(401, http.Json{
				"message": "Unauthenticated",
			})
		}

		var user models.User
		err = facades.Orm().Query().Where("id", payload.Key).FirstOrFail(&user)

		if err != nil {
			ctx.Request().AbortWithStatusJson(401, http.Json{
				"message": "Unauthenticated",
			})
		}

		if role != "" && user.Role != role {
			ctx.Request().AbortWithStatusJson(403, http.Json{
				"message": "Forbidden",
			})
		}

		facades.Auth(ctx).Login(&user)

		ctx.Request().Next()
	}
}
