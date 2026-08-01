package http

import "github.com/gin-gonic/gin"

type WebResponse struct {
	Sukses bool        `json:"sukses"`
	Data   interface{} `json:"data,omitempty"`
	Error  string      `json:"error,omitempty"`
}

func SendSuccess(c *gin.Context, statusCode int, data interface{}) {
	c.JSON(statusCode, WebResponse{
		Sukses: true,
		Data:   data,
	})
}

func SendError(c *gin.Context, statusCode int, message string) {
	c.JSON(statusCode, WebResponse{
		Sukses: false,
		Error:  message,
	})
}