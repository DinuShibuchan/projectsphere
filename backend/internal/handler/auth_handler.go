package handler

import (
	"net/http"

	"github.com/beinex/projectsphere/backend/internal/domain"
	"github.com/beinex/projectsphere/backend/internal/dto"
	"github.com/beinex/projectsphere/backend/internal/middleware"
	"github.com/beinex/projectsphere/backend/internal/service"
	"github.com/beinex/projectsphere/backend/internal/util"
	"github.com/gin-gonic/gin"
)

type AuthHandler struct {
	authSvc *service.AuthService
}

func NewAuthHandler(authSvc *service.AuthService) *AuthHandler {
	return &AuthHandler{authSvc: authSvc}
}

// Login godoc
// @Summary      Authenticate user
// @Description  Logs in a Platform Super Admin or Tenant User and returns a JWT token
// @Tags         Auth
// @Accept       json
// @Produce      json
// @Param        request body dto.LoginRequest true "Login credentials"
// @Success      200 {object} util.DataEnvelope
// @Failure      400 {object} util.ErrorEnvelope
// @Failure      401 {object} util.ErrorEnvelope
// @Router       /auth/login [post]
func (h *AuthHandler) Login(c *gin.Context) {
	var req dto.LoginRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.HandleError(c, domain.NewValidationError(err.Error()))
		return
	}
	res, err := h.authSvc.Login(c.Request.Context(), req)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, res)
}

// Logout godoc
// @Summary      Logout user
// @Tags         Auth
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} util.DataEnvelope
// @Router       /auth/logout [post]
func (h *AuthHandler) Logout(c *gin.Context) {
	c.JSON(http.StatusOK, util.DataEnvelope{Data: gin.H{"message": "Logged out successfully"}})
}

// Me godoc
// @Summary      Get current authenticated user profile
// @Tags         Auth
// @Security     BearerAuth
// @Produce      json
// @Success      200 {object} util.DataEnvelope
// @Failure      401 {object} util.ErrorEnvelope
// @Router       /auth/me [get]
func (h *AuthHandler) Me(c *gin.Context) {
	userID, ok := middleware.MustUserID(c)
	if !ok {
		util.HandleError(c, domain.NewUnauthorizedError("Authentication required"))
		return
	}
	profile, err := h.authSvc.GetMe(c.Request.Context(), userID)
	if err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, profile)
}

func (h *AuthHandler) ChangePassword(c *gin.Context) {
	userID, ok := middleware.MustUserID(c)
	if !ok {
		util.HandleError(c, domain.NewUnauthorizedError("Authentication required"))
		return
	}
	var req dto.ChangePasswordRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		util.HandleError(c, domain.NewValidationError(err.Error()))
		return
	}
	if err := h.authSvc.ChangePassword(c.Request.Context(), userID, req); err != nil {
		util.HandleError(c, err)
		return
	}
	util.OK(c, gin.H{"message": "Password updated successfully"})
}
