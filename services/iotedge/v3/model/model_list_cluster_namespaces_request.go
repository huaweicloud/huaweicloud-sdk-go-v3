package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListClusterNamespacesRequest Request Object
type ListClusterNamespacesRequest struct {

	// 边缘集群ID
	ClusterId string `json:"cluster_id"`

	// 每页记录数，默认值为10，取值区间为1-1000。
	Limit *int32 `json:"limit,omitempty"`

	// 查询的起始位置，取值范围为非负整数，默认为0。
	Offset *int32 `json:"offset,omitempty"`
}

func (o ListClusterNamespacesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListClusterNamespacesRequest struct{}"
	}

	return strings.Join([]string{"ListClusterNamespacesRequest", string(data)}, " ")
}
