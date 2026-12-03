package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListClusterStatisticsRequest Request Object
type ListClusterStatisticsRequest struct {

	// **参数解释**: 集群ID列表，用于批量查询指定集群的资源统计信息。可从查询集群列表接口获取。 **约束限制**: 最多20个ID，多个ID以逗号分隔。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	ClusterIds *[]string `json:"cluster_ids,omitempty"`

	// **参数解释**: 集群资源分页查询单页记录数量。 **约束限制**: 不涉及。 **取值范围**: 1~20。 **默认取值**: 10。
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**: 分页标记，本次请求获取该标记后的资源，base64编码。 **约束限制**: 不涉及。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	Marker *string `json:"marker,omitempty"`
}

func (o ListClusterStatisticsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListClusterStatisticsRequest struct{}"
	}

	return strings.Join([]string{"ListClusterStatisticsRequest", string(data)}, " ")
}
