package apitokens

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/hex"

	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

func User(r *web.Request) (*models.User, error) {
	token := r.BearerToken()
	if token == "" {
		return nil, nil
	}

	sum := sha256.Sum256([]byte(token))
	user, err := model.Query[models.User]().
		WhereEq("api_token", hex.EncodeToString(sum[:])).
		First(r)

	return auth.Found(&user, err)
}

func Issue(ctx context.Context, user *models.User) (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}

	plain := hex.EncodeToString(raw)
	sum := sha256.Sum256([]byte(plain))
	hashed := hex.EncodeToString(sum[:])

	user.APIToken = &hashed
	if err := model.Save(ctx, user); err != nil {
		return "", err
	}

	return plain, nil
}

func Revoke(ctx context.Context, user *models.User) error {
	user.APIToken = nil

	return model.Save(ctx, user)
}
