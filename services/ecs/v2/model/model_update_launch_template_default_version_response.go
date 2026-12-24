package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateLaunchTemplateDefaultVersionResponse Response Object
type UpdateLaunchTemplateDefaultVersionResponse struct {
	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o UpdateLaunchTemplateDefaultVersionResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateLaunchTemplateDefaultVersionResponse struct{}"
	}

	return strings.Join([]string{"UpdateLaunchTemplateDefaultVersionResponse", string(data)}, " ")
}
