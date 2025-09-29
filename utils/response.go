package utils

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response is a struct for JSON response with fixed key order.
type Response struct {
	Code   int         `json:"code"`
	Status string      `json:"status"`
	Data   interface{} `json:"data"`
}

// JSONResponse is a utility function to return a structured JSON response
func JSONResponse(c *gin.Context, code int, messages interface{}) {
	resp := Response{
		Code:   code,
		Status: http.StatusText(code),
		Data:   messages,
	}
	c.JSON(code, resp)
}
