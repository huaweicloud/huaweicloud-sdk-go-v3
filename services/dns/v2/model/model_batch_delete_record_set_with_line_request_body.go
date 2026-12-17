package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeleteRecordSetWithLineRequestBody **参数解释：** 批量删除域名下的记录集请求，包含待删除的记录集ID列表。 **约束限制：** 不涉及。
type BatchDeleteRecordSetWithLineRequestBody struct {

	// **参数解释：** 记录集ID列表。该字段为字符串数组，每个元素为一条记录集ID。 获取方式：通过查询域名下的记录集列表（ShowRecordSetByZone）接口获取。 **约束限制：** 最多支持100个。
	RecordsetIds []string `json:"recordset_ids"`
}

func (o BatchDeleteRecordSetWithLineRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteRecordSetWithLineRequestBody struct{}"
	}

	return strings.Join([]string{"BatchDeleteRecordSetWithLineRequestBody", string(data)}, " ")
}
