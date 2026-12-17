package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// IgnoreInsufficientData **参数解释**： 指标无数据上报时无数据处理方法，是否忽略数据不足状态的告警（废弃字段，请使用新参数no_data_processing_mode）。 **约束限制**： 不涉及 **取值范围**： - true：忽略，不产生无数据告警。 - false：不忽略，产生无数据告警。 **默认取值**： false
type IgnoreInsufficientData struct {
}

func (o IgnoreInsufficientData) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "IgnoreInsufficientData struct{}"
	}

	return strings.Join([]string{"IgnoreInsufficientData", string(data)}, " ")
}
