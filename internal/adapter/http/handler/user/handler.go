package user

import (
	"net"
	"net/http"
	"strings"

	"github.com/jose-villedaa/auth-22/internal/adapter/http/handler"
	usecaseuser "github.com/jose-villedaa/auth-22/internal/usecase/user"
)

// Handler groups the HTTP handlers for user and auth endpoints.
type Handler struct {
	uc usecaseuser.UserUseCase
}

func NewHandler(uc usecaseuser.UserUseCase) *Handler {
	return &Handler{uc: uc}
}

// GetByID handles GET /users/{id}.
//
//	@Summary		Get a user by ID
//	@Description	Fetches a single user account by its UUID.
//	@Tags			users
//	@Produce		json
//	@Param			id	path		string	true	"User ID (UUID)"
//	@Success		200	{object}	UserResponse
//	@Failure		400	{object}	handler.ErrorResponse
//	@Failure		404	{object}	handler.ErrorResponse
//	@Failure		500	{object}	handler.ErrorResponse
//	@Router			/users/{id} [get]
func (h *Handler) GetByID(w http.ResponseWriter, r *http.Request) error {
	out, err := h.uc.Get(r.Context(), usecaseuser.GetInput{ID: r.PathValue("id")})
	if err != nil {
		return err
	}
	handler.WriteJSON(w, http.StatusOK, newUserResponse(out.User))
	return nil
}

// Register handles POST /auth/register.
//
//	@Summary		Register a new account
//	@Description	Creates a new user account with an email and password.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		RegisterRequest	true	"Registration payload"
//	@Success		201		{object}	UserResponse
//	@Failure		400		{object}	handler.ErrorResponse
//	@Failure		409		{object}	handler.ErrorResponse
//	@Failure		500		{object}	handler.ErrorResponse
//	@Router			/auth/register [post]
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) error {
	var req RegisterRequest
	if err := handler.DecodeJSON(r, &req); err != nil {
		return err
	}

	out, err := h.uc.Register(r.Context(), usecaseuser.RegisterInput{
		Email:    req.Email,
		Password: req.Password,
	})
	if err != nil {
		return err
	}

	handler.WriteJSON(w, http.StatusCreated, newUserResponse(out.User))
	return nil
}

// Login handles POST /auth/login.
//
//	@Summary		Authenticate and start a session
//	@Description	Verifies credentials and returns an access token plus a refresh-token-backed session.
//	@Tags			auth
//	@Accept			json
//	@Produce		json
//	@Param			request	body		LoginRequest	true	"Login payload"
//	@Success		200		{object}	LoginResponse
//	@Failure		400		{object}	handler.ErrorResponse
//	@Failure		401		{object}	handler.ErrorResponse
//	@Failure		500		{object}	handler.ErrorResponse
//	@Router			/auth/login [post]
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) error {
	var req LoginRequest
	if err := handler.DecodeJSON(r, &req); err != nil {
		return err
	}

	out, err := h.uc.Login(r.Context(), usecaseuser.LoginInput{
		Email:      req.Email,
		Password:   req.Password,
		IPAddress:  clientIP(r),
		UserAgent:  r.UserAgent(),
		DeviceName: req.DeviceName,
	})
	if err != nil {
		return err
	}

	handler.WriteJSON(w, http.StatusOK, newLoginResponse(
		out.AccessToken,
		out.RefreshToken,
		out.SessionID,
		out.ExpiresIn,
		out.User,
	))
	return nil
}

// RegisterRoutes mounts user and auth routes on mux.
func RegisterRoutes(mux *http.ServeMux, h *Handler) {
	mux.Handle("GET /users/{id}", handler.Handler(h.GetByID))
	mux.Handle("POST /auth/register", handler.Handler(h.Register))
	mux.Handle("POST /auth/login", handler.Handler(h.Login))
}

func clientIP(r *http.Request) string {
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		return strings.TrimSpace(parts[0])
	}
	if xri := r.Header.Get("X-Real-IP"); xri != "" {
		return xri
	}
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return r.RemoteAddr
	}
	return host
}
