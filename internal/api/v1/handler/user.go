package V1handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UserHandler struct {
}

func NewUserHandler() *UserHandler {
	return &UserHandler{}
}

func (u *UserHandler) GetUserV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Get all users v1",
		"data":    "",
	})
}

func (u *UserHandler) GetUserByIdV1(ctx *gin.Context) {

	idStr := ctx.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "ID must be a number",
		})
		return
	}

	if id <= 0 {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "ID must be positive",
		})
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Get users by id v1",
		"user_id": id,
	})
}

func (u *UserHandler) GetUserByUuidV1(ctx *gin.Context) {

	idStr := ctx.Param("uuid")

	id, err := uuid.Parse(idStr)

	if err != nil {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "UUID must be a valid UUID",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Get users by uuid v1",
		"user_id": id,
	})
}

func (u *UserHandler) PostUserV1(ctx *gin.Context) {
	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Create users by id v1",
		"data":    "",
	})
}

func (u *UserHandler) PutUserV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Update users by id v1",
		"data":    "",
	})
}

func (u *UserHandler) DeleteUserV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Delete users by id v1",
		"data":    "",
	})
}
