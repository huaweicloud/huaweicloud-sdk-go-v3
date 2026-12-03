package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeleteAssistAuthConfigsRequest Request Object
type BatchDeleteAssistAuthConfigsRequest struct {
	Body *BatchDeleteAssistAuthConfigRequest `json:"body,omitempty"`
}

func (o BatchDeleteAssistAuthConfigsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteAssistAuthConfigsRequest struct{}"
	}

	return strings.Join([]string{"BatchDeleteAssistAuthConfigsRequest", string(data)}, " ")
}
