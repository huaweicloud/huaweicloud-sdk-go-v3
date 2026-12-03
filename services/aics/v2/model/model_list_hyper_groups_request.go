package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListHyperGroupsRequest Request Object
type ListHyperGroupsRequest struct {

	// **参数解释**: 超节点组唯一标识UUID，用于精确筛选指定超节点组。 **取值范围**: UUID格式。
	Id *string `json:"id,omitempty"`

	// **参数解释**: 集群唯一标识UUID。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	ClusterId *string `json:"cluster_id,omitempty"`

	// **参数解释**: 分页查询单页记录数量。 **约束限制**: 不涉及。 **取值范围**: 1~100。 **默认取值**: 20。
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**: 分页标记，本次请求获取该标记后的资源，base64编码。 **约束限制**: 不涉及。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	Marker *string `json:"marker,omitempty"`
}

func (o ListHyperGroupsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListHyperGroupsRequest struct{}"
	}

	return strings.Join([]string{"ListHyperGroupsRequest", string(data)}, " ")
}
