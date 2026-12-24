package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateLaunchTemplateDefaultVersionRequest Request Object
type UpdateLaunchTemplateDefaultVersionRequest struct {

	// 模板ID。
	LaunchTemplateId string `json:"launch_template_id"`

	Body *UpdateLaunchTemplateDefaultVersionRequestBody `json:"body,omitempty"`
}

func (o UpdateLaunchTemplateDefaultVersionRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateLaunchTemplateDefaultVersionRequest struct{}"
	}

	return strings.Join([]string{"UpdateLaunchTemplateDefaultVersionRequest", string(data)}, " ")
}
