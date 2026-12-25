// Package transport exposes internal account administration.
package transport

import (
	"net/http"
	"time"

	auth "github.com/safrizalaji16/antrein/backend/internal/auth/domain"
	"github.com/safrizalaji16/antrein/backend/internal/platform/httpserver"
	usersapp "github.com/safrizalaji16/antrein/backend/internal/users/app"
	users "github.com/safrizalaji16/antrein/backend/internal/users/domain"
)

type Handler struct{ Service *usersapp.Service }

func (h Handler) Register(router *httpserver.Router, internal httpserver.Middleware) {
	router.Handle("GET /api/v1/admin/users", h.list, internal)
	router.Handle("POST /api/v1/admin/users", h.create, internal)
	router.Handle("PUT /api/v1/admin/users/{id}", h.update, internal)
	router.Handle("POST /api/v1/admin/users/{id}/reset-password", h.reset, internal)
	router.Handle("GET /api/v1/admin/roles", h.roles, internal)
}

type userView struct {
	ID          string     `json:"id"`
	Name        string     `json:"name"`
	Login       string     `json:"login"`
	Role        string     `json:"role"`
	RoleName    string     `json:"roleName"`
	Status      string     `json:"status"`
	LocationIDs []string   `json:"locationIds"`
	LastLoginAt *time.Time `json:"lastLoginAt"`
	CreatedAt   time.Time  `json:"createdAt"`
}

func view(u users.User) userView {
	if u.LocationIDs == nil {
		u.LocationIDs = []string{}
	}
	return userView{ID: u.ID, Name: u.Name, Login: u.Login, Role: u.Role, RoleName: u.RoleName, Status: u.Status, LocationIDs: u.LocationIDs, LastLoginAt: u.LastLoginAt, CreatedAt: u.CreatedAt}
}

type input struct {
	Name        string   `json:"name"`
	Login       string   `json:"login"`
	Role        string   `json:"role"`
	Status      string   `json:"status"`
	LocationIDs []string `json:"locationIds"`
	Password    string   `json:"password"`
}

func (h Handler) list(w http.ResponseWriter, r *http.Request) error {
	items, err := h.Service.List(r.Context(), auth.PrincipalFrom(r.Context()))
	if err != nil {
		return err
	}
	output := make([]userView, len(items))
	for index, item := range items {
		output[index] = view(item)
	}
	return httpserver.Data(w, http.StatusOK, output)
}

func (h Handler) create(w http.ResponseWriter, r *http.Request) error {
	var body input
	if err := httpserver.Decode(w, r, &body); err != nil {
		return err
	}
	user, err := h.Service.Create(r.Context(), auth.PrincipalFrom(r.Context()), usersapp.Input(body))
	if err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusCreated, view(user))
}

func (h Handler) update(w http.ResponseWriter, r *http.Request) error {
	id, err := httpserver.ID(r, "id")
	if err != nil {
		return err
	}
	var body input
	if err := httpserver.Decode(w, r, &body); err != nil {
		return err
	}
	user, err := h.Service.Update(r.Context(), auth.PrincipalFrom(r.Context()), id, usersapp.Input(body))
	if err != nil {
		return err
	}
	return httpserver.Data(w, http.StatusOK, view(user))
}

func (h Handler) reset(w http.ResponseWriter, r *http.Request) error {
	id, err := httpserver.ID(r, "id")
	if err != nil {
		return err
	}
	var body struct {
		Password string `json:"password"`
	}
	if err := httpserver.Decode(w, r, &body); err != nil {
		return err
	}
	if err := h.Service.ResetPassword(r.Context(), auth.PrincipalFrom(r.Context()), id, body.Password); err != nil {
		return err
	}
	return httpserver.NoContent(w)
}

func (h Handler) roles(w http.ResponseWriter, r *http.Request) error {
	items, err := h.Service.Roles(r.Context(), auth.PrincipalFrom(r.Context()))
	if err != nil {
		return err
	}
	type roleView struct {
		Code        string   `json:"code"`
		Name        string   `json:"name"`
		GlobalScope bool     `json:"globalScope"`
		Permissions []string `json:"permissions"`
	}
	output := make([]roleView, len(items))
	for index, item := range items {
		output[index] = roleView{Code: item.Code, Name: item.Name, GlobalScope: item.GlobalScope, Permissions: item.Permissions}
	}
	return httpserver.Data(w, http.StatusOK, output)
}
