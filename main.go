package main

import (
	V1handler "dangtrinh010428/Manager-user-api/internal/api/v1/handler"
	V2handler "dangtrinh010428/Manager-user-api/internal/api/v2/handler"

	"github.com/gin-gonic/gin"
)

func main() {
	r := gin.Default()

	v1 := r.Group("/api/v1")
	{
		user := v1.Group("/users")
		{
			userHandlerV1 := V1handler.NewUserHandler()
			user.GET("", userHandlerV1.GetUserV1)
			user.GET("/:id", userHandlerV1.GetUserByIdV1)
			user.GET("/admin/:uuid", userHandlerV1.GetUserByUuidV1)
			user.POST("", userHandlerV1.PostUserV1)
			user.PUT("/:id", userHandlerV1.PutUserV1)
			user.DELETE("/:id", userHandlerV1.DeleteUserV1)
		}

		product := v1.Group("/product")
		{
			ProductHandlerV1 := V1handler.NewProductHandler()
			product.GET("", ProductHandlerV1.GetProductV1)
			product.GET("/:slug", ProductHandlerV1.GetProductBySlugV1)
			product.POST("", ProductHandlerV1.PostProductV1)
			product.PUT("/:id", ProductHandlerV1.PutProductV1)
			product.DELETE("/:id", ProductHandlerV1.DeleteProductV1)
		}

		category := v1.Group("/categories")
		{
			CategoryHandlerV1 := V1handler.NewCategoryHandler()
			category.GET("", CategoryHandlerV1.GetCategoryV1)
			category.GET("/:category", CategoryHandlerV1.GetCategoryByCategoryV1)
			category.POST("", CategoryHandlerV1.PostCategoryV1)
			category.PUT("/:id", CategoryHandlerV1.PutCategoryV1)
			category.DELETE("/:id", CategoryHandlerV1.DeleteCategoryV1)
		}
	}

	v2 := r.Group("/api/v2")
	{
		user := v2.Group("/users")
		{
			userHandlerV2 := V2handler.NewUserHandler()
			user.GET("", userHandlerV2.GetUserV2)
			user.GET("/:id", userHandlerV2.GetUserByIdV2)
			user.POST("", userHandlerV2.PostUserV2)
			user.PUT("/:id", userHandlerV2.PutUserV2)
			user.DELETE("/:id", userHandlerV2.DeleteUserV2)
		}
	}

	r.Run("127.0.0.1:8080")
}
