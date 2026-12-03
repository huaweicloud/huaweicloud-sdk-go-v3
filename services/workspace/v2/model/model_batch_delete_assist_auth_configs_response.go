package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeleteAssistAuthConfigsResponse Response Object
type BatchDeleteAssistAuthConfigsResponse struct {
	HttpStatusCode int `json:"-"`
}

func (o BatchDeleteAssistAuthConfigsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteAssistAuthConfigsResponse struct{}"
	}

	return strings.Join([]string{"BatchDeleteAssistAuthConfigsResponse", string(data)}, " ")
}
