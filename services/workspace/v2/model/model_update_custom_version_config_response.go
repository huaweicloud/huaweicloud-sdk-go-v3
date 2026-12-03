package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateCustomVersionConfigResponse Response Object
type UpdateCustomVersionConfigResponse struct {
	Body           *interface{} `json:"body,omitempty"`
	HttpStatusCode int          `json:"-"`
}

func (o UpdateCustomVersionConfigResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateCustomVersionConfigResponse struct{}"
	}

	return strings.Join([]string{"UpdateCustomVersionConfigResponse", string(data)}, " ")
}
