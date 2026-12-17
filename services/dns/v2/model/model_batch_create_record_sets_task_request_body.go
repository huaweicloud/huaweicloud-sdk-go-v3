package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchCreateRecordSetsTaskRequestBody **参数解释：** 批量创建记录集任务请求，包含待创建的记录集列表。 **约束限制：** 不涉及。
type BatchCreateRecordSetsTaskRequestBody struct {

	// **参数解释：** 批量创建记录集列表。 该字段为数组，每个元素包含记录集ID、名称、类型、TTL及解析记录值列表等字段。 **约束限制：** - 每个任务支持创建1~2000条记录集。
	Recordsets []BatchCreateRecordSetsTaskItem `json:"recordsets"`
}

func (o BatchCreateRecordSetsTaskRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchCreateRecordSetsTaskRequestBody struct{}"
	}

	return strings.Join([]string{"BatchCreateRecordSetsTaskRequestBody", string(data)}, " ")
}
