package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CloseAutoSqlLimitingResponse Response Object
type CloseAutoSqlLimitingResponse struct {

	// 调用正常时，返回“successful”。
	Resp           *string `json:"resp,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o CloseAutoSqlLimitingResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CloseAutoSqlLimitingResponse struct{}"
	}

	return strings.Join([]string{"CloseAutoSqlLimitingResponse", string(data)}, " ")
}
