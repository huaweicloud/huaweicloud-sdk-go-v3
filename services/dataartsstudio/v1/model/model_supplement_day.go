package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// SupplementDay 补数据天信息。
type SupplementDay struct {

	// **参数解释**： 补数据业务日期，13位毫秒时间戳（当天0点）。 **取值范围**： 13位毫秒时间戳。
	Day *int64 `json:"day,omitempty"`

	// **参数解释**： 补数据天状态。 **取值范围**： - SUCCESS：成功 - RUNNING：运行中 - WAITING：等待 - FAIL：失败 - EXCEPTION：运行异常
	Status *string `json:"status,omitempty"`

	// **参数解释**： 时区偏移。 **取值范围**： 形如+08:00的时区偏移。
	ZoneOffset *string `json:"zone_offset,omitempty"`
}

func (o SupplementDay) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SupplementDay struct{}"
	}

	return strings.Join([]string{"SupplementDay", string(data)}, " ")
}
