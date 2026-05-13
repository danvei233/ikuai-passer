package response

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"ikuaipasser/internal/support"
)

func OK(ctx *gin.Context, data interface{}) {
	ctx.JSON(http.StatusOK, gin.H{
		"code":    http.StatusOK,
		"message": "ok",
		"data":    data,
	})
}

func Created(ctx *gin.Context, data interface{}) {
	ctx.JSON(http.StatusCreated, gin.H{
		"code":    http.StatusCreated,
		"message": "created",
		"data":    data,
	})
}

func Error(ctx *gin.Context, err error) {
	if appErr, ok := support.AsAppError(err); ok {
		ctx.JSON(appErr.Status, appErr)
		return
	}

	ctx.JSON(http.StatusInternalServerError, gin.H{
		"code":    http.StatusInternalServerError,
		"message": "internal server error",
		"detail":  err.Error(),
	})
}
