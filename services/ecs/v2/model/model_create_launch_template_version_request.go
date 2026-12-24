package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateLaunchTemplateVersionRequest Request Object
type CreateLaunchTemplateVersionRequest struct {
	Body *CreateLaunchTemplateVersionRequestBody `json:"body,omitempty"`
}

func (o CreateLaunchTemplateVersionRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateLaunchTemplateVersionRequest struct{}"
	}

	return strings.Join([]string{"CreateLaunchTemplateVersionRequest", string(data)}, " ")
}
