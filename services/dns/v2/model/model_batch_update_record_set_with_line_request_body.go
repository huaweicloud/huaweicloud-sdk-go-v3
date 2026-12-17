package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchUpdateRecordSetWithLineRequestBody **参数解释：** 批量修改记录集请求，包含待修改的记录集列表。 **约束限制：** 不涉及。
type BatchUpdateRecordSetWithLineRequestBody struct {

	// **参数解释：** 记录集列表。 该字段为数组，每个元素包含记录集ID、名称、类型、TTL及解析记录值列表等字段。 **约束限制：**  最多支持50个。
	Recordsets []BatchUpdateRecordSet `json:"recordsets"`
}

func (o BatchUpdateRecordSetWithLineRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchUpdateRecordSetWithLineRequestBody struct{}"
	}

	return strings.Join([]string{"BatchUpdateRecordSetWithLineRequestBody", string(data)}, " ")
}
