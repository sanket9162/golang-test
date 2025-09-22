package main

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"
	"webtest/pkg/data"

	"github.com/golang-jwt/jwt/v5"
)

const jwtTokenExpiry = time.Minute * 15
const refreshTokenExpiry = time.Hour * 24

type TokenPairs struct {
	Token              string `josn:"access_token"`
	refreshTokenExpiry string `json:"refresh_token"`
}

type Claims struct {
	UserName string `json:"name"`
	jwt.RegisteredClaims
}

func (app *application) getTokenFromHeaderandVerify(w http.ResponseWriter, r *http.Request) (string, *Claims, error) {
	// we expect our authorization header to look like this:
	// Bearer <token>
	// add a heaader
	w.Header().Add("Very", "Authorization")

	// get the authorization header
	authHeader := r.Header.Get("Authorization")

	//sanity check
	if authHeader == "" {
		return "", nil, errors.New("no auth header")
	}

	// split the header on spaces
	headerParts := strings.Split(authHeader, "")
	if len(headerParts) != 2 {
		return "", nil, errors.New("invalid auth header")
	}

	// check to see if we have the word "Bearer"
	if headerParts[0] != "Bearer" {
		return "", nil, errors.New("unauthroized: no Bearer")
	}

	token := headerParts[1]

	// declear an empty Claims variable
	Claims := &Claims{}

	// parse the token with out claims (we read into claims), using out secret (from the receiver)
	_, err := jwt.ParseWithClaims(token, Claims, func(token *jwt.Token) (interface{}, error) {
		// validate the signing algorithm
		if _, ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("unexvepected signing method: %v", token.Header["alg"])
		}
		return []byte(app.JWTSecret), nil
	})

	// check for an error; note that this catches expired tokens as well.
	if err != nil {
		if strings.HasPrefix(err.Error(), "token is expired by") {
			return "", nil, errors.New("expired token")
		}
		return "", nil, err
	}

	// make sure that we issed this token
	if Claims.Issuer != app.Domain {
		return "", nil, errors.New("incorrect issuer")
	}

	// valid token
	return token, Claims, nil
}

func (app *application) generateTOkenPair(user *data.User) (TokenPairs, error) {
	// create the token
	token := jwt.New(jwt.SigningMethodHS256)

	// set claims
	Claims := token.Claims.(jwt.MapClaims)
	Claims["name"] = fmt.Sprintf("%s %s", user.FirstName, user.LastName)
	Claims["sub"] = fmt.Sprint(user.ID)
	Claims["aud"] = app.Domain
	Claims["iss"] = app.Domain
	if user.IsAdmin == 1 {
		Claims["admin"] = true
	} else {
		Claims["admin"] = false
	}

	// set the expiry
	Claims["exp"] = time.Now().Add(jwtTokenExpiry).Unix()

	// create the signed token
	signedAccessToken, err := token.SignedString([]byte(app.JWTSecret))
	if err != nil {
		return TokenPairs{}, err
	}

	// create the refresh token
	refreshToken := jwt.New(jwt.SigningMethodHS256)
	refreshTokenClaims := refreshToken.Claims.(jwt.MapClaims)
	refreshTokenClaims["sub"] = fmt.Sprint(user.ID)

	// set expiryl must be longer than jwt expiry
	refreshTokenClaims["exp"] = time.Now().Add(refreshTokenExpiry).Unix()

	// create signed refresh token
	signedRefreshToken, err := refreshToken.SignedString([]byte(app.JWTSecret))
	if err != nil {
		return TokenPairs{}, err
	}

	var TokenPairs = TokenPairs{
		Token:              signedAccessToken,
		refreshTokenExpiry: signedRefreshToken,
	}

	return TokenPairs, nil

}
