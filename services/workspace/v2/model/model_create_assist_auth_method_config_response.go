package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateAssistAuthMethodConfigResponse Response Object
type CreateAssistAuthMethodConfigResponse struct {
	Data           *CreateAssistAuthMethodConfigResponseBodyData `json:"data,omitempty"`
	HttpStatusCode int                                           `json:"-"`
}

func (o CreateAssistAuthMethodConfigResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateAssistAuthMethodConfigResponse struct{}"
	}

	return strings.Join([]string{"CreateAssistAuthMethodConfigResponse", string(data)}, " ")
}
