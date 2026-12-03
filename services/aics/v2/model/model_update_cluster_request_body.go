package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type UpdateClusterRequestBody struct {

	// **参数解释**: 集群名称。 **约束限制**: 修改时同 project 下不可重复。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **默认取值**: 不涉及。
	Name *string `json:"name,omitempty"`

	// **参数解释**: 集群描述。 **约束限制**: 不涉及。 **取值范围**: 最长256字符。 **默认取值**: 不涉及。
	Description *string `json:"description,omitempty"`
}

func (o UpdateClusterRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateClusterRequestBody struct{}"
	}

	return strings.Join([]string{"UpdateClusterRequestBody", string(data)}, " ")
}
