package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// AcceptScheduledEventRequest Request Object
type AcceptScheduledEventRequest struct {

	// **参数解释**: 计划事件ID，可以从查询计划事件列表接口的响应中获取。 **约束限制**: 不涉及。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	ScheduledEventId string `json:"scheduled_event_id"`
}

func (o AcceptScheduledEventRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AcceptScheduledEventRequest struct{}"
	}

	return strings.Join([]string{"AcceptScheduledEventRequest", string(data)}, " ")
}
