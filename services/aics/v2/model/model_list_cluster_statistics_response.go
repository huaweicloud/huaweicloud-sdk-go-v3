package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListClusterStatisticsResponse Response Object
type ListClusterStatisticsResponse struct {
	PageInfo *PageInfo `json:"page_info,omitempty"`

	// **参数解释**: 集群资源统计信息列表。 **取值范围**: 不涉及
	ClusterStatistics *[]ClusterStatistics `json:"cluster_statistics,omitempty"`
	HttpStatusCode    int                  `json:"-"`
}

func (o ListClusterStatisticsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListClusterStatisticsResponse struct{}"
	}

	return strings.Join([]string{"ListClusterStatisticsResponse", string(data)}, " ")
}
