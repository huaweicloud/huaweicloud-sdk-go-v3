package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowHypernodeTypeRequest Request Object
type ShowHypernodeTypeRequest struct {

	// **参数解释**: 超节点规格标识，用于唯一标识一个超节点规格。 **约束限制**: 不涉及。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。可通过查询超节点规格列表获取。 **默认取值**: 不涉及。
	HypernodeTypeId string `json:"hypernode_type_id"`
}

func (o ShowHypernodeTypeRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowHypernodeTypeRequest struct{}"
	}

	return strings.Join([]string{"ShowHypernodeTypeRequest", string(data)}, " ")
}
