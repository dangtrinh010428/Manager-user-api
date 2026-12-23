package V2handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type UserHandler struct {
}

func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

func (u *UserHandler) GetUserV2(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Get all users V2",
		"data":    "",
	})
}

func (u *UserHandler) GetUserByIdV2(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Get users by id V2",
		"data":    "",
	})
}

func (u *UserHandler) PostUserV2(ctx *gin.Context) {
	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Create users by id V2",
		"data":    "",
	})
}

func (u *UserHandler) PutUserV2(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Update users by id V2",
		"data":    "",
	})
}

func (u *UserHandler) DeleteUserV2(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Delete users by id V2",
		"data":    "",
	})
}
