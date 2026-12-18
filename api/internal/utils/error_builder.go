package utils

import (
	"api/pkg/constant"
	"errors"
	"fmt"
	"net/http"
	"runtime/debug"
	"strings"

	"github.com/gin-gonic/gin"
	log "github.com/sirupsen/logrus"
)

func PanicException(responseKey constant.ResponseStatus) {
	PanicException_(responseKey.GetResponseStatus(), responseKey.GetResponseMessage())
}

func PanicException_(key string, message string) {
	err := errors.New(message)
	err = fmt.Errorf("%s: %w", key, err)
	if err != nil {
		panic(err)
	}
}

func PanicHandler(c *gin.Context) {

	if err := recover(); err != nil {
		fmt.Printf("Stack trace:\n%s\n", debug.Stack())
		str := fmt.Sprint(err)
		strArr := strings.SplitN(str, ":", 2)

		key := strArr[0]
		msg := strings.Trim(strArr[1], " ")
		log.Info(key)

		switch key {
		case
			constant.DataNotFound.GetResponseStatus():
			c.JSON(http.StatusBadRequest, BuildResponse_(key, msg, Null()))
			c.Abort()
		case
			constant.Unauthorized.GetResponseStatus():
			c.JSON(http.StatusUnauthorized, BuildResponse_(key, msg, Null()))
			c.Abort()
		default:
			c.JSON(http.StatusInternalServerError, BuildResponse_(key, msg, Null()))
			c.Abort()
		}
	}
}

func PanicUnknown(err error) {
	panic(map[string]interface{}{
		"code":    500,
		"type":    "UNKNOWN_ERROR",
		"message": err.Error(),
	})
}
func PanicBadRequest(err error) {
	panic(map[string]interface{}{
		"code":    400,
		"type":    "BAD_REQUEST",
		"message": err.Error(),
	})
}

func PanicInternal(err error) {
	panic(map[string]interface{}{
		"code":    500,
		"type":    "INTERNAL_ERROR",
		"message": "internal server error",
	})
}
