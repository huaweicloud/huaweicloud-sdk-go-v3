package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowAdvancedAlarmConfigResponse Response Object
type ShowAdvancedAlarmConfigResponse struct {

	// 总数
	Total *int32 `json:"total,omitempty"`

	// item
	Items          *[]AlarmConfigItem `json:"items,omitempty"`
	HttpStatusCode int                `json:"-"`
}

func (o ShowAdvancedAlarmConfigResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowAdvancedAlarmConfigResponse struct{}"
	}

	return strings.Join([]string{"ShowAdvancedAlarmConfigResponse", string(data)}, " ")
}
