package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchCreatePublicRecordsetsTaskRequestBody **参数解释：** 批量创建公网记录集任务请求，包含待创建的记录集列表。 **约束限制：** 不涉及。
type BatchCreatePublicRecordsetsTaskRequestBody struct {

	// **参数解释：** 批量创建记录集列表。 该字段为数组，每个元素包含记录集ID、名称、类型、TTL及解析记录值列表等字段。 **约束限制：** 不涉及。
	Recordsets []BatchCreatePublicRecordsetsTaskItem `json:"recordsets"`
}

func (o BatchCreatePublicRecordsetsTaskRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchCreatePublicRecordsetsTaskRequestBody struct{}"
	}

	return strings.Join([]string{"BatchCreatePublicRecordsetsTaskRequestBody", string(data)}, " ")
}
