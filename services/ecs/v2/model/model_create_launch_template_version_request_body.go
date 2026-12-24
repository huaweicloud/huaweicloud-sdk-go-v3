package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type CreateLaunchTemplateVersionRequestBody struct {

	// 启动模板id
	LaunchTemplateId string `json:"launch_template_id"`

	LaunchTemplateVersion *CreateLaunchTemplateVersionRequestBodyLaunchTemplateVersion `json:"launch_template_version"`

	// 预检，只校验权限等初级信息。
	DryRun *bool `json:"dry_run,omitempty"`
}

func (o CreateLaunchTemplateVersionRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateLaunchTemplateVersionRequestBody struct{}"
	}

	return strings.Join([]string{"CreateLaunchTemplateVersionRequestBody", string(data)}, " ")
}
