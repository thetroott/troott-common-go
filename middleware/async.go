package middleware

import "github.com/gin-gonic/gin"

type AsyncHandlerFunc func(*gin.Context) error

func AsyncHandler(handler AsyncHandlerFunc) gin.HandlerFunc {
	return func(context *gin.Context) {
		if err := handler(context); err != nil {
			_ = context.Error(err)
		}
	}
}
