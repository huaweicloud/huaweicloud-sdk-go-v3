package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateHypernodeMetadataRequest Request Object
type UpdateHypernodeMetadataRequest struct {

	// **参数解释**: 超节点唯一标识UUID。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	HypernodeId string `json:"hypernode_id"`

	Body *UpdateHypernodeMetadataRequestBody `json:"body,omitempty"`
}

func (o UpdateHypernodeMetadataRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateHypernodeMetadataRequest struct{}"
	}

	return strings.Join([]string{"UpdateHypernodeMetadataRequest", string(data)}, " ")
}
