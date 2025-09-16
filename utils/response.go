package utils

import "github.com/gin-gonic/gin"

type ErrorResponse struct {
	Code    int    `json:"code"`    // HTTP 状态码
	Message string `json:"message"` // 简短描述
}

type SuccessResponse struct {
	Code int         `json:"code"`
	Data interface{} `json:"data"`
}

func RespondError(c *gin.Context, code int, msg string) {
	c.JSON(code, ErrorResponse{
		Code:    code,
		Message: msg,
	})
	c.Abort()
}

func RespondSuccess(c *gin.Context, data interface{}) {
	c.JSON(200, SuccessResponse{
		Code: 200,
		Data: data,
	})
}
