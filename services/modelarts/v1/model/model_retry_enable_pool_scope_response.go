package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RetryEnablePoolScopeResponse Response Object
type RetryEnablePoolScopeResponse struct {
	Body           *interface{} `json:"body,omitempty"`
	HttpStatusCode int          `json:"-"`
}

func (o RetryEnablePoolScopeResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RetryEnablePoolScopeResponse struct{}"
	}

	return strings.Join([]string{"RetryEnablePoolScopeResponse", string(data)}, " ")
}
