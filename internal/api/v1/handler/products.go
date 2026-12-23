package V1handler

import (
	"net/http"
	"regexp"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
}

var slugRegex = regexp.MustCompile(`^[a-z0-9]+(?:[-.][a-z0-9]+)*$`)

func NewProductHandler() *ProductHandler {
	return &ProductHandler{}
}

// products
func (p *ProductHandler) GetProductV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Get all product v1",
		"data":    "",
	})
}

func (p *ProductHandler) GetProductByIdV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Get product by id v1",
		"data":    "",
	})
}

func (p *ProductHandler) GetProductBySlugV1(ctx *gin.Context) {

	slug := ctx.Param("slug")

	if !slugRegex.MatchString(slug) {
		ctx.JSON(http.StatusBadRequest, gin.H{
			"error": "Slug must contain  only lowercase letter, number, hyphens and dots",
		})
		return
	}

	ctx.JSON(http.StatusOK, gin.H{
		"message": "Get product by slug v1",
		"slug":    slug,
	})
}

func (p *ProductHandler) PostProductV1(ctx *gin.Context) {
	ctx.JSON(http.StatusCreated, gin.H{
		"message": "Create product by id v1",
		"data":    "",
	})
}

func (p *ProductHandler) PutProductV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Update product by id v1",
		"data":    "",
	})
}

func (p *ProductHandler) DeleteProductV1(ctx *gin.Context) {
	ctx.JSON(http.StatusOK, gin.H{
		"message": "Delete product by id v1",
		"data":    "",
	})
}
