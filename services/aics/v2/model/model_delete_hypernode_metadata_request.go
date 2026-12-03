package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteHypernodeMetadataRequest Request Object
type DeleteHypernodeMetadataRequest struct {

	// **参数解释**: 超节点唯一标识UUID。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	HypernodeId string `json:"hypernode_id"`

	// **参数解释** : 元数据键。 **约束限制** : 不允许传入以_sys_开头的key或系统保留key值。 **取值范围** : 长度1-200，只能由英文字母、数字及\"_\"、\"-\"、\".\"、\":\"组成。 **默认取值** : 不涉及。
	Key string `json:"key"`
}

func (o DeleteHypernodeMetadataRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteHypernodeMetadataRequest struct{}"
	}

	return strings.Join([]string{"DeleteHypernodeMetadataRequest", string(data)}, " ")
}
