package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type CreateLaunchTemplateVersionRequestBodyLaunchTemplateVersion struct {
	TemplateData *TemplateData `json:"template_data,omitempty"`

	// 版本描述
	VersionDescription *string `json:"version_description,omitempty"`
}

func (o CreateLaunchTemplateVersionRequestBodyLaunchTemplateVersion) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateLaunchTemplateVersionRequestBodyLaunchTemplateVersion struct{}"
	}

	return strings.Join([]string{"CreateLaunchTemplateVersionRequestBodyLaunchTemplateVersion", string(data)}, " ")
}
