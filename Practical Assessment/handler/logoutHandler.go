package handler

import (
	"net/http"
	"practical-assessment/model"
	"practical-assessment/service"
	"strings"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type LogoutHandler struct {
	logoutService *service.LogoutService
}

func NewUserlogout(logoutService *service.LogoutService) *LogoutHandler {
	return &LogoutHandler{
		logoutService: logoutService,
	}
}

// @Summary user logout
// @Description user logouts using this API
// @Tags auth
// @Produce json
// @Security BearerAuth
// @Success 200 {object} model.BFFLogoutResponse "user logout successfully"
// @Failure 404 {object} model.ErrorAPIResponse "record not found"
// @Failure 500 {object} model.ErrorAPIResponse "Internal server error"
// @Router /auth/logout [post]
func (uLogout *LogoutHandler) UserLogout(ctx *gin.Context) {
	logger := logrus.New()

	userId := ctx.GetInt64("userID")

	err := uLogout.logoutService.UserLogout(ctx.Request.Context(), logger, userId)

	if err != nil {
		if strings.Contains(err.Error(), "error in expiring the data in radis") {
			logger.Error("error in expiring the data in radis")
			errorMsg := model.ErrorMessage{
				Key:     "redis",
				Message: "error in expiring the data in radis",
			}
			ctx.IndentedJSON(http.StatusNotFound, &model.ErrorAPIResponse{
				ErrorMsg: errorMsg,
				Message:  "logout failed",
			})
			return
		}

		logger.Error("internal server error")
		errorMsg := model.ErrorMessage{
			Key:     "server",
			Message: "internal server error",
		}
		ctx.IndentedJSON(http.StatusInternalServerError, &model.ErrorAPIResponse{
			ErrorMsg: errorMsg,
			Message:  "logout failed",
		})
		return

	}

	ctx.IndentedJSON(http.StatusOK, model.BFFLogoutResponse{
		Status: "successful",
	})
}
