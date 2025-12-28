package handler

import (
	"doce-controle/internal/middleware"
	"doce-controle/internal/service"
	"doce-controle/pkg/jsonutil"
	"fmt"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/google/uuid"
)

type UserHandler struct {
	s service.UserService
}

func NewUserHandler(s service.UserService) *UserHandler {
	return &UserHandler{s: s}
}

type signUpPayload struct {
	Name     string `json:"name" validate:"required,min=3,max=50"`
	Email    string `json:"email" validate:"required,email,max=254"`
	Password string `json:"password" validate:"required,min=3,max=60"`
}

func (h *UserHandler) HandleSignUp(w http.ResponseWriter, r *http.Request) {
	var payload signUpPayload
	if err := jsonutil.ParseJSON(w, r, &payload); err != nil {
		jsonutil.WriteError(w, http.StatusBadRequest, err)
		return
	}

	if err := Validate.Struct(payload); err != nil {
		errors := err.(validator.ValidationErrors)
		jsonutil.WriteError(w, http.StatusBadRequest,
			fmt.Errorf("invalid payload: %w", errors),
		)
		return
	}

	id, err := h.s.RegisterUser(r.Context(),
		payload.Name,
		payload.Email,
		payload.Password,
	)
	if err != nil {
		jsonutil.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	jsonutil.WriteJSON(w, http.StatusCreated, map[string]uuid.UUID{"id": id})
}

type signInPayload struct {
	Email    string `json:"email" validate:"required,email,max=254"`
	Password string `json:"password" validate:"required,min=3,max=60"`
}

func (h *UserHandler) HandleSignIn(w http.ResponseWriter, r *http.Request) {
	var payload signInPayload
	if err := jsonutil.ParseJSON(w, r, &payload); err != nil {
		jsonutil.WriteError(w, http.StatusBadRequest, err)
		return
	}

	if err := Validate.Struct(payload); err != nil {
		errors := err.(validator.ValidationErrors)
		jsonutil.WriteError(w, http.StatusBadRequest,
			fmt.Errorf("invalid payload: %w", errors),
		)
		return
	}

	ip := r.RemoteAddr
	userAgent := r.UserAgent()

	token, err := h.s.AuthenticateUser(r.Context(),
		payload.Email,
		payload.Password,
		ip, userAgent,
	)
	if err != nil {
		jsonutil.WriteError(w, http.StatusUnauthorized, err)
		return
	}

	jsonutil.WriteJSON(w, http.StatusCreated, map[string]string{"token": token})
}

type googleLoginRequest struct {
	Code string `json:"code" validate:"required"`
}

func (h *UserHandler) HandleSignInWithGoogle(w http.ResponseWriter, r *http.Request) {
	var payload googleLoginRequest
	if err := jsonutil.ParseJSON(w, r, &payload); err != nil {
		jsonutil.WriteError(w, http.StatusBadRequest, err)
		return
	}

	if err := Validate.Struct(payload); err != nil {
		errors := err.(validator.ValidationErrors)
		jsonutil.WriteError(w, http.StatusBadRequest,
			fmt.Errorf("invalid payload: %w", errors),
		)
		return
	}

	ip := r.RemoteAddr
	userAgent := r.UserAgent()

	token, err := h.s.AuthenticateWithGoogle(r.Context(),
		payload.Code,
		ip, userAgent,
	)
	if err != nil {
		jsonutil.WriteError(w, http.StatusUnauthorized, err)
		return
	}

	jsonutil.WriteJSON(w, http.StatusOK, map[string]string{"token": token})
}

func (h *UserHandler) HandleSignOut(w http.ResponseWriter, r *http.Request) {
	token := getTokenFromRequest(r)
	if token == "" {
		jsonutil.WriteError(w, http.StatusUnauthorized, fmt.Errorf("no token provided"))
		return
	}

	if err := h.s.Logout(r.Context(), token); err != nil {
		jsonutil.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *UserHandler) HandleListSessions(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		jsonutil.WriteError(w, http.StatusUnauthorized, fmt.Errorf("user not found"))
		return
	}

	sessions, err := h.s.GetActiveSessions(r.Context(), userID)
	if err != nil {
		jsonutil.WriteError(w, http.StatusInternalServerError, err)
		return
	}

	jsonutil.WriteJSON(w, http.StatusOK, sessions)
}

func (h *UserHandler) HandleRevokeAllSessions(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.GetUserID(r.Context())
	if !ok {
		jsonutil.WriteError(w, http.StatusUnauthorized, fmt.Errorf("user not found"))
		return
	}

	if err := h.s.RevokeAllSessions(r.Context(), userID); err != nil {
		jsonutil.WriteError(w, http.StatusInternalServerError, err)
	}

	w.WriteHeader(http.StatusOK)
}

type forgotPasswordPayload struct {
	Email string `json:"email" validate:"required,email"`
}

func (h *UserHandler) HandleForgotPassword(w http.ResponseWriter, r *http.Request) {
	payload, ok := jsonutil.ParseAndValidatePayload[forgotPasswordPayload](w, r)
	if !ok {
		return
	}

	if err := h.s.ForgotPassword(r.Context(), payload.Email); err != nil {
		jsonutil.WriteError(w, http.StatusBadRequest, err)
		return
	}

	w.WriteHeader(http.StatusOK)
}

type resetPasswordPayload struct {
	Token       string `json:"token" validate:"required"`
	NewPassword string `json:"new_password" validate:"required,min=3,max=60"`
}

func (h *UserHandler) HandleResetPassword(w http.ResponseWriter, r *http.Request) {
	payload, ok := jsonutil.ParseAndValidatePayload[resetPasswordPayload](w, r)
	if !ok {
		return
	}

	if err := h.s.ResetPassword(r.Context(),
		payload.Token, payload.NewPassword,
	); err != nil {
		jsonutil.WriteError(w, http.StatusBadRequest, err)
	}

	w.WriteHeader(http.StatusOK)
}

func getTokenFromRequest(r *http.Request) string {
	authHeader := r.Header.Get("Authorization")
	if len(authHeader) > 7 && authHeader[:7] == "Bearer " {
		return authHeader[7:]
	}
	return r.URL.Query().Get("token")
}
