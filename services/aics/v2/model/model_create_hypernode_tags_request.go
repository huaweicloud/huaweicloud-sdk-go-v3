package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateHypernodeTagsRequest Request Object
type CreateHypernodeTagsRequest struct {

	// **参数解释**: 超节点资源 ID。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	HypernodeId string `json:"hypernode_id"`

	Body *ResourceTagBatchActionRequestBody `json:"body,omitempty"`
}

func (o CreateHypernodeTagsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateHypernodeTagsRequest struct{}"
	}

	return strings.Join([]string{"CreateHypernodeTagsRequest", string(data)}, " ")
}
