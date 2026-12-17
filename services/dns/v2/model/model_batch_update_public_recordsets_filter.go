package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type BatchUpdatePublicRecordsetsFilter struct {

	// **参数解释：** 过滤条件之间的关系。 **约束限制：** 不涉及。 **取值范围：** - OR：表示条件之间为“或”关系，满足任一条件即可匹配。 - AND：表示条件之间为“与”关系，需同时满足所有条件才能匹配。  **默认取值：** 不涉及。
	Relation string `json:"relation"`

	// **参数解释：** 条件列表。 该字段为数组，每个元素定义一条匹配规则，用于批量任务的筛选条件。 **约束限制：** 不涉及。
	Conditions []BatchUpdatePublicRecordsetsConditionvalue `json:"conditions"`
}

func (o BatchUpdatePublicRecordsetsFilter) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchUpdatePublicRecordsetsFilter struct{}"
	}

	return strings.Join([]string{"BatchUpdatePublicRecordsetsFilter", string(data)}, " ")
}
