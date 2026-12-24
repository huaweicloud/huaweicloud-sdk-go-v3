package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type UpdateLaunchTemplateDefaultVersionRequestBody struct {

	// 默认版本号
	DefaultVersion int32 `json:"default_version"`
}

func (o UpdateLaunchTemplateDefaultVersionRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateLaunchTemplateDefaultVersionRequestBody struct{}"
	}

	return strings.Join([]string{"UpdateLaunchTemplateDefaultVersionRequestBody", string(data)}, " ")
}
