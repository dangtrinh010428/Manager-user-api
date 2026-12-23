package V1handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

type CategoryHandler struct {
}

var validCategory = map[string]bool{
	"php":    true,
	"python": true,
	"golang": true,
}

func NewCategoryHandler() *CategoryHandler {
	return &CategoryHandler{}
}

func (p *CategoryHandler) GetCategoryV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Get all category v1",
		"data":    "",
	})
}

func (p *CategoryHandler) GetCategoryByIdV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Get category by id v1",
		"data":    "",
	})
}

func (p *CategoryHandler) GetCategoryBySlugV1(ctx *gin.Context) {

	slug := ctx.Param("slug")

	if !slugRegex.MatchString(slug) {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Slug must contain  only lowercase letter, number, hyphens and dots",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Get category by slug v1",
		"slug":    slug,
	})
}

func (p *CategoryHandler) GetCategoryByCategoryV1(ctx *gin.Context) {

	category := ctx.Param("category")

	if !validCategory[category] {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Category must be one of: PHP, Python, Golang",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message":  "Category found",
		"category": category,
	})
}

func (p *CategoryHandler) PostCategoryV1(ctx *gin.Context) {
	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Create category by id v1",
		"data":    "",
	})
}

func (p *CategoryHandler) PutCategoryV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Update category by id v1",
		"data":    "",
	})
}

func (p *CategoryHandler) DeleteCategoryV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Delete category by id v1",
		"data":    "",
	})
}
