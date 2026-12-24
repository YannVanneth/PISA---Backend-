package oauthcallbacks

import (
	"fmt"
	"net/http"
	"strings"

	"go.laravel.com/date"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/actions"
	"app/handlers/apitokens"
	"app/models"
)

type callbackInput struct {
	Email       string `json:"email" transform:"lowercase"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	IDToken     string `json:"id_token"`
	AccessToken string `json:"access_token"`
}

func Store(r *web.Request) *web.Response {
	provider := r.PathValue("provider")
	body, err := r.Bind[callbackInput]()
	if err != nil {
		return web.Fail(err)
	}
	if body.AccessToken == "" && body.IDToken == "" {
		return web.JSON(map[string]any{
			"message": "An OAuth id_token or access_token is required.",
		}).WithStatus(http.StatusUnprocessableEntity)
	}

	email := body.Email
	if email == "" {
		email = fmt.Sprintf("%s-user-%d@pisa.local", provider, date.Now(r).UnixNano())
	}

	user, err := model.Query[models.User]().WhereEq("email", email).First(r)
	if err != nil {
		hashed, hashErr := hash.Make(r, actions.GenerateOTP()+"-oauth-secret")
		if hashErr != nil {
			return web.Fail(hashErr)
		}

		firstName := body.FirstName
		if firstName == "" {
			firstName = "PISA"
		}
		lastName := body.LastName
		if lastName == "" {
			lastName = "Chef"
		}

		now := date.Now(r)
		user = models.User{
			Name:            strings.TrimSpace(firstName + " " + lastName),
			FirstName:       firstName,
			LastName:        lastName,
			Email:           email,
			Password:        hashed,
			IsVerified:      1,
			EmailVerifiedAt: &now,
		}
		if err := model.Create(r, &user); err != nil {
			return web.Fail(err)
		}
	}

	token, err := apitokens.Issue(r, &user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"message": "Authentication successful.",
		"data": map[string]any{
			"token": token,
			"user":  user.Resource(),
		},
	})
}
