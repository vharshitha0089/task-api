package middleware

import (
	"fmt"

	"github.com/gin-gonic/gin"
)

func Logger() gin.HandlerFunc {
	return func(c *gin.Context) { //it contains request and response information
		fmt.Println("logger middleware executed")
		fmt.Println("Request:", c.Request.Method, c.Request.URL.Path)

		c.Next() //goes to next middleware

		fmt.Println("Response Status:", c.Writer.Status())
	}
}
