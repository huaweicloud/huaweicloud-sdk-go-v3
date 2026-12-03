package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type Metadata struct {

	// **参数解释**: 元数据键。 **约束限制**: 不允许传入黑名单中的key或以_sys_开头的key。 **取值范围**: 长度1-200，只能由英文字母、数字及\"_\"、\"-\"、\".\"、\":\"组成。 **默认取值**: 不涉及。
	Key string `json:"key"`

	// **参数解释**: 元数据值。 **约束限制**: 不涉及。 **取值范围**: 长度0-200。 **默认取值**: 不涉及。
	Value string `json:"value"`
}

func (o Metadata) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Metadata struct{}"
	}

	return strings.Join([]string{"Metadata", string(data)}, " ")
}
