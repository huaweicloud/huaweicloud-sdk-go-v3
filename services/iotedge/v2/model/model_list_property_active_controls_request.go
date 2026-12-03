package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListPropertyActiveControlsRequest Request Object
type ListPropertyActiveControlsRequest struct {

	// 边缘节点ID
	EdgeNodeId string `json:"edge_node_id"`

	// 设备ID
	DeviceId string `json:"device_id"`

	// 设备服务id。可选，在属性平铺场景不需要填，如果不填则表示service_id为空字符串
	ServiceId *string `json:"service_id,omitempty"`

	// 设备属性。必选
	Property string `json:"property"`

	// 每页记录数，默认值为10，取值区间为1-1000
	Limit *int32 `json:"limit,omitempty"`

	// 查询的起始位置，取值范围为非负整数，默认为0
	Offset *int32 `json:"offset,omitempty"`
}

func (o ListPropertyActiveControlsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListPropertyActiveControlsRequest struct{}"
	}

	return strings.Join([]string{"ListPropertyActiveControlsRequest", string(data)}, " ")
}
