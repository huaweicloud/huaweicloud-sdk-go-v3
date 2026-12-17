package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowAdvancedAlarmConfigRequest Request Object
type ShowAdvancedAlarmConfigRequest struct {

	// 开始查询的偏移量，默认值：0
	Offset *int32 `json:"offset,omitempty"`

	// 每页显示的条目数量，默认值：100
	Limit *int32 `json:"limit,omitempty"`
}

func (o ShowAdvancedAlarmConfigRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowAdvancedAlarmConfigRequest struct{}"
	}

	return strings.Join([]string{"ShowAdvancedAlarmConfigRequest", string(data)}, " ")
}
