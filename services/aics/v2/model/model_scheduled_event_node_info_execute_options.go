package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ScheduledEventNodeInfoExecuteOptions **参数解释**: 执行选项。 **取值范围**: 不涉及。
type ScheduledEventNodeInfoExecuteOptions struct {

	// **参数解释**: 本地盘序列号。本地盘换盘（localdisk-recovery）类型的计划事件前提条件是有一个告警，本地盘序列号可以从该告警中获取，当计划事件类型为\"localdisk-recovery\"时，serial_number为必选字段。 **约束限制**: 数组元素个数不超过32个，每个元素长度范围为1~255个字符。 **取值范围**: 不涉及。
	SerialNumber *[]string `json:"serial_number,omitempty"`
}

func (o ScheduledEventNodeInfoExecuteOptions) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ScheduledEventNodeInfoExecuteOptions struct{}"
	}

	return strings.Join([]string{"ScheduledEventNodeInfoExecuteOptions", string(data)}, " ")
}
