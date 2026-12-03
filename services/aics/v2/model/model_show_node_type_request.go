package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowNodeTypeRequest Request Object
type ShowNodeTypeRequest struct {

	// **参数解释**: 节点规格标识，用于唯一标识一个节点规格。 **约束限制**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **取值范围**: 例如：aics.a5-e.8.server。可通过查询节点规格列表获取。 **默认取值**: 不涉及。
	NodeTypeId string `json:"node_type_id"`
}

func (o ShowNodeTypeRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowNodeTypeRequest struct{}"
	}

	return strings.Join([]string{"ShowNodeTypeRequest", string(data)}, " ")
}
