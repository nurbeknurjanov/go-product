package http

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"github.com/go-chi/chi/v5"
	"github.com/nurbeknurjanov/go-product/internal/domains"
	"github.com/nurbeknurjanov/go-product/pkg/auth"
	"github.com/nurbeknurjanov/go-product/pkg/render"
	"net/http"
	"strconv"
	"strings"
)

func Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		Authorization := r.Header.Get(auth.AccessTokenHeaderName)
		if Authorization == "" {
			render.Error(w, r, render.ErrHttpNotAuthorized, http.StatusUnauthorized)
			return
		}

		parts := strings.SplitN(Authorization, " ", 2)
		if len(parts) != 2 || strings.ToLower(parts[0]) != "bearer" {
			render.Error(w, r, render.ErrHttpNotAuthorized, http.StatusUnauthorized)
			return
		}

		accessToken := parts[1]
		mapData, err := auth.ParseToken(accessToken)
		if err != nil {
			render.Error(w, r, fmt.Errorf("parse access token %w", err), http.StatusUnauthorized)
			return
		}

		j := &bytes.Buffer{}
		json.NewEncoder(j).Encode(mapData)

		m := &domains.User{}
		json.NewDecoder(j).Decode(m)

		ctx := context.WithValue(r.Context(), auth.UserCtx, m)
		r = r.WithContext(ctx)
		next.ServeHTTP(w, r)
	})
}

func IsAdministrator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		u := ctx.Value(auth.UserCtx).(*domains.User)

		if u.Email != "nurbek.nurjanov@mail.ru" {
			render.Error(w, r, render.ErrHttpForbidden, http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func Owner(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()
		u := ctx.Value(auth.UserCtx).(*domains.User)

		id := chi.URLParam(r, "id")
		ID, _ := strconv.Atoi(id)

		if u.ID != ID {
			render.Error(w, r, render.ErrHttpForbidden, http.StatusForbidden)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func HasRefreshToken(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		refreshToken := r.Header.Get(auth.RefreshTokenHeaderName)
		if refreshToken == "" {
			render.Error(w, r, render.ErrHttpNotAuthorized, http.StatusUnauthorized)
			return
		}

		u, err := auth.ParseToken(refreshToken)
		if err != nil {
			render.Error(w, r, fmt.Errorf("parse refresh token %w", err), http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), auth.UserCtx, u)
		r = r.WithContext(ctx)
		next.ServeHTTP(w, r)
	})
}
