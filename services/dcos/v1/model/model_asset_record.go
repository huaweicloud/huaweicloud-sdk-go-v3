package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// AssetRecord 资产变更记录
type AssetRecord struct {

	// 工单号
	OrderNumber *string `json:"order_number,omitempty"`

	// 工单名称
	OrderName *string `json:"order_name,omitempty"`

	// 故障件序列号
	FaultAccessoriesSn *string `json:"fault_accessories_sn,omitempty"`

	// 新件序列号
	NewAccessoriesSn *string `json:"new_accessories_sn,omitempty"`

	// 设备序列号
	DeviceSn *string `json:"device_sn,omitempty"`

	// 处理时间
	HandleTime *string `json:"handle_time,omitempty"`

	// 创建时间
	CreateTime *string `json:"create_time,omitempty"`

	// 工单完成时间
	EndTime *string `json:"end_time,omitempty"`
}

func (o AssetRecord) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AssetRecord struct{}"
	}

	return strings.Join([]string{"AssetRecord", string(data)}, " ")
}
