package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowProductConfigRequest Request Object
type ShowProductConfigRequest struct {

	// 协议类型
	ProtocolType string `json:"protocol_type"`

	// 每页记录数，默认值为10，取值区间为1-1000
	Limit *int32 `json:"limit,omitempty"`

	// 查询的起始位置，取值范围为非负整数，默认为0
	Offset *int32 `json:"offset,omitempty"`
}

func (o ShowProductConfigRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowProductConfigRequest struct{}"
	}

	return strings.Join([]string{"ShowProductConfigRequest", string(data)}, " ")
}
