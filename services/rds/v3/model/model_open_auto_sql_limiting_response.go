package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// OpenAutoSqlLimitingResponse Response Object
type OpenAutoSqlLimitingResponse struct {

	// 调用正常时，返回“successful”。
	Resp           *string `json:"resp,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o OpenAutoSqlLimitingResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "OpenAutoSqlLimitingResponse struct{}"
	}

	return strings.Join([]string{"OpenAutoSqlLimitingResponse", string(data)}, " ")
}
