package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowPointsRequest Request Object
type ShowPointsRequest struct {

	// 边缘节点ID
	EdgeNodeId string `json:"edge_node_id"`

	// 采集数据源id，创建数据源配置时设置，节点下唯一。
	DsId string `json:"ds_id"`

	// 每页记录数，默认值为10，取值区间为1-1000
	Limit *int32 `json:"limit,omitempty"`

	// 查询的起始位置，取值范围为非负整数，默认为0
	Offset *int32 `json:"offset,omitempty"`
}

func (o ShowPointsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowPointsRequest struct{}"
	}

	return strings.Join([]string{"ShowPointsRequest", string(data)}, " ")
}
