package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateAssistAuthMethodConfigRequest Request Object
type CreateAssistAuthMethodConfigRequest struct {
	Body *CreateAssistAuthMethodConfigRequestBody `json:"body,omitempty"`
}

func (o CreateAssistAuthMethodConfigRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateAssistAuthMethodConfigRequest struct{}"
	}

	return strings.Join([]string{"CreateAssistAuthMethodConfigRequest", string(data)}, " ")
}
