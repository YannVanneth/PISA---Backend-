package authapi

import (
	"crypto/rand"
	"fmt"
	"math/big"
	"net/http"
	"strings"
	"time"

	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/handlers/apitokens"
	"app/models"
)

type loginInput struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (f *loginInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.Password, rule.Required),
	)
}

type registerInput struct {
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	Password  string `json:"password"`
}

func (f *registerInput) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Email, rule.Required, rule.Email),
		rule.Field(&f.FirstName, rule.Required, rule.Max(100)),
		rule.Field(&f.LastName, rule.Required, rule.Max(100)),
		rule.Field(&f.Password, rule.Required, rule.Min(6), hash.Password),
	)
}

type otpQuery struct {
	Email   string `json:"email"`
	OTPCode string `json:"otp_code"`
}

type otpBody struct {
	Email   string `json:"email"`
	OTPCode string `json:"otp_code"`
}

type cancelInput struct {
	Email string `json:"email"`
}

type socialInput struct {
	Email     string `json:"email"`
	FirstName string `json:"first_name"`
	LastName  string `json:"last_name"`
	IDToken   string `json:"id_token"`
	Token     string `json:"access_token"`
}

type updateProfileInput struct {
	FirstName *string `json:"first_name"`
	LastName  *string `json:"last_name"`
	Password  *string `json:"password"`
	ImageURL  *string `json:"image_url"`
}

func Login(r *web.Request) *web.Response {
	form, err := r.Validate[loginInput]()
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().
		WhereEq("email", strings.ToLower(strings.TrimSpace(form.Email))).
		First(r)
	if err != nil || !hash.Check(form.Password, user.Password) {
		return web.JSON(map[string]any{
			"message": "Invalid email or password",
		}).WithStatus(http.StatusUnauthorized)
	}

	token, err := apitokens.Issue(r, &user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"message":         "Login successful",
		"token":           token,
		"user_profile_id": user.ID,
		"user":            user.ProfilePayload(),
	})
}

func Register(r *web.Request) *web.Response {
	form, err := r.Validate[registerInput]()
	if err != nil {
		return web.Fail(err)
	}

	email := strings.ToLower(strings.TrimSpace(form.Email))
	exists, err := model.Query[models.User]().WhereEq("email", email).Exists(r)
	if err != nil {
		return web.Fail(err)
	}
	if exists {
		return web.JSON(map[string]any{
			"is_available": false,
			"message":      "Email is already registered",
		}).WithStatus(http.StatusConflict)
	}

	hashed, err := hash.Make(r, form.Password)
	if err != nil {
		return web.Fail(err)
	}

	otp := generateOTP()
	exp := time.Now().Add(15 * time.Minute)
	user := models.User{
		Name:            strings.TrimSpace(form.FirstName + " " + form.LastName),
		FirstName:       form.FirstName,
		LastName:        form.LastName,
		Email:           email,
		Password:        hashed,
		OTPCode:         &otp,
		OTPCodeExpireAt: &exp,
	}
	if err := model.Create(r, &user); err != nil {
		return web.Fail(err)
	}

	token, err := apitokens.Issue(r, &user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"is_available":    true,
		"message":         "Registration successful. Please verify your OTP.",
		"token":           token,
		"user_profile_id": user.ID,
	}).WithStatus(http.StatusCreated)
}

func SendRegisterOTP(r *web.Request) *web.Response {
	q, err := r.Query[otpQuery]()
	if err != nil || q.Email == "" {
		return web.JSON(map[string]any{"message": "Email is required"}).WithStatus(http.StatusBadRequest)
	}

	user, err := model.Query[models.User]().WhereEq("email", strings.ToLower(q.Email)).First(r)
	if err != nil {
		return web.JSON(map[string]any{"message": "User not found"}).WithStatus(http.StatusNotFound)
	}

	if user.OTPCode == nil || *user.OTPCode == "" {
		otp := generateOTP()
		exp := time.Now().Add(15 * time.Minute)
		user.OTPCode = &otp
		user.OTPCodeExpireAt = &exp
		if err := model.Save(r, &user); err != nil {
			return web.Fail(err)
		}
	}

	return web.JSON(map[string]any{"message": "OTP sent"})
}

func ForgotPassword(r *web.Request) *web.Response {
	q, err := r.Query[otpQuery]()
	if err != nil || q.Email == "" {
		return web.JSON(map[string]any{"message": "Email is required"}).WithStatus(http.StatusBadRequest)
	}

	user, err := model.Query[models.User]().WhereEq("email", strings.ToLower(q.Email)).First(r)
	if err != nil {
		return web.JSON(map[string]any{"message": "User not found"}).WithStatus(http.StatusNotFound)
	}

	otp := generateOTP()
	exp := time.Now().Add(15 * time.Minute)
	user.OTPCode = &otp
	user.OTPCodeExpireAt = &exp
	if err := model.Save(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"message": "Password reset OTP sent"})
}

func VerifyOTP(r *web.Request) *web.Response {
	var email, code string
	if r.Method == http.MethodGet {
		q, err := r.Query[otpQuery]()
		if err != nil {
			return web.Fail(err)
		}
		email, code = q.Email, q.OTPCode
	} else {
		body, err := r.Bind[otpBody]()
		if err != nil {
			return web.Fail(err)
		}
		email, code = body.Email, body.OTPCode
	}

	user, err := model.Query[models.User]().WhereEq("email", strings.ToLower(email)).First(r)
	if err != nil || user.OTPCode == nil || *user.OTPCode != code {
		return web.JSON(map[string]any{
			"is_valid": false,
			"message":  "Invalid OTP code",
		}).WithStatus(http.StatusUnprocessableEntity)
	}

	now := time.Now()
	user.IsVerified = 1
	user.EmailVerifiedAt = &now
	user.OTPCode = nil
	user.OTPCodeExpireAt = nil
	if err := model.Save(r, &user); err != nil {
		return web.Fail(err)
	}

	token, err := apitokens.Issue(r, &user)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"is_valid": true,
		"token":    token,
		"user":     user.ProfilePayload(),
	})
}

func CancelRegistration(r *web.Request) *web.Response {
	body, err := r.Bind[cancelInput]()
	if err != nil || body.Email == "" {
		return web.JSON(map[string]any{"isCanceled": false}).WithStatus(http.StatusBadRequest)
	}

	user, err := model.Query[models.User]().
		WhereEq("email", strings.ToLower(body.Email)).
		WhereEq("is_verified", 0).
		First(r)
	if err != nil {
		return web.JSON(map[string]any{"isCanceled": false})
	}

	if err := model.Delete(r, &user); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{"isCanceled": true})
}

func GoogleCallback(r *web.Request) *web.Response {
	return handleSocialCallback(r, "google")
}

func FacebookCallback(r *web.Request) *web.Response {
	return handleSocialCallback(r, "facebook")
}

func handleSocialCallback(r *web.Request, provider string) *web.Response {
	body, err := r.Bind[socialInput]()
	if err != nil {
		return web.Fail(err)
	}
	if body.Token == "" && body.IDToken == "" {
		return web.JSON(map[string]any{"error": "Missing OAuth token"}).WithStatus(http.StatusBadRequest)
	}

	email := strings.ToLower(strings.TrimSpace(body.Email))
	if email == "" {
		email = fmt.Sprintf("%s-user-%d@pisa.local", provider, time.Now().UnixNano())
	}

	user, err := model.Query[models.User]().WhereEq("email", email).First(r)
	if err != nil {
		hashed, hashErr := hash.Make(r, generateOTP()+"-social-pass")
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
		user = models.User{
			Name:       strings.TrimSpace(firstName + " " + lastName),
			FirstName:  firstName,
			LastName:   lastName,
			Email:      email,
			Password:   hashed,
			IsVerified: 1,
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
		"token":           token,
		"user_profile_id": user.ID,
		"user":            user.ProfilePayload(),
	})
}

func ShowProfile(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	user, err := model.Query[models.User]().Find(r, id)
	if err != nil {
		return web.JSON(map[string]any{"message": "User not found"}).WithStatus(http.StatusNotFound)
	}

	return web.JSON(user.ProfilePayload())
}

func UpdateProfile(r *web.Request) *web.Response {
	id, err := r.PathInt("id")
	if err != nil {
		return web.Fail(err)
	}

	current := models.CurrentUser(r)
	if current == nil || current.ID != id {
		return web.JSON(map[string]any{"message": "Forbidden"}).WithStatus(http.StatusForbidden)
	}

	body, err := r.Bind[updateProfileInput]()
	if err != nil {
		return web.Fail(err)
	}

	if body.FirstName != nil && *body.FirstName != "" {
		current.FirstName = *body.FirstName
	}
	if body.LastName != nil && *body.LastName != "" {
		current.LastName = *body.LastName
	}
	current.Name = strings.TrimSpace(current.FirstName + " " + current.LastName)

	if body.ImageURL != nil && *body.ImageURL != "" {
		current.ImageURL = body.ImageURL
	}
	if body.Password != nil && *body.Password != "" {
		hashed, hashErr := hash.Make(r, *body.Password)
		if hashErr != nil {
			return web.Fail(hashErr)
		}
		current.Password = hashed
	}

	if err := model.Save(r, current); err != nil {
		return web.Fail(err)
	}

	return web.JSON(map[string]any{
		"message": "Profile updated",
		"data":    current.ProfilePayload(),
	})
}

func generateOTP() string {
	n, err := rand.Int(rand.Reader, big.NewInt(9000))
	if err != nil {
		return "1234"
	}
	return fmt.Sprintf("%04d", n.Int64()+1000)
}
