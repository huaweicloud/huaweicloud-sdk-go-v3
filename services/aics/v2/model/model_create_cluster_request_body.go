package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type CreateClusterRequestBody struct {

	// **参数解释**: 集群名称。 **约束限制**: 用户的集群名称不可重复。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **默认取值**: 不涉及。
	Name string `json:"name"`

	// **参数解释**: 可用区标识。 **约束限制**: 当前用户项目下的可用区ID。 **取值范围**: 长度1-256，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **默认取值**: 不涉及。
	AvailabilityZoneId string `json:"availability_zone_id"`

	// **参数解释**: 集群描述。 **约束限制**: 不涉及。 **取值范围**: 最长256字符。 **默认取值**: 不涉及。
	Description *string `json:"description,omitempty"`
}

func (o CreateClusterRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateClusterRequestBody struct{}"
	}

	return strings.Join([]string{"CreateClusterRequestBody", string(data)}, " ")
}
