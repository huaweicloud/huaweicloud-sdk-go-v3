package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// PatchPluginRequestBody 更新插件的请求体。
type PatchPluginRequestBody struct {
	Spec *PluginSpec `json:"spec"`
}

func (o PatchPluginRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "PatchPluginRequestBody struct{}"
	}

	return strings.Join([]string{"PatchPluginRequestBody", string(data)}, " ")
}
