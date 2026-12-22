package common

import (
	"errors"
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
)

type AppError struct {
	Status  int
	Message string
}

func (e *AppError) Error() string {
	return e.Message
}

func BadRequest(message string) error {
	return &AppError{Status: http.StatusBadRequest, Message: message}
}

func NotFound(message string) error {
	return &AppError{Status: http.StatusNotFound, Message: message}
}

func Conflict(message string) error {
	return &AppError{Status: http.StatusConflict, Message: message}
}

func Unavailable(message string) error {
	return &AppError{Status: http.StatusServiceUnavailable, Message: message}
}

func RespondError(c *gin.Context, err error) {
	var appError *AppError
	if errors.As(err, &appError) {
		c.JSON(appError.Status, gin.H{"error": appError.Message})
		return
	}
	logrus.WithError(err).WithField("path", c.Request.URL.Path).Error("request failed")
	c.JSON(http.StatusInternalServerError, gin.H{"error": "internal server error"})
}
