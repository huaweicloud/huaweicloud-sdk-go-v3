package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchSetRecordSetsStatusRequestBody **参数解释：** 批量设置记录集状态请求，包含待设置的记录集状态及记录集ID列表。 **约束限制：** 不涉及。
type BatchSetRecordSetsStatusRequestBody struct {

	// **参数解释：** 待设置记录集状态。 **约束限制：** 不涉及。 **取值范围：** - DISABLE：暂停解析 - ENABLE：启用解析  **默认取值：** 不涉及。
	Status string `json:"status"`

	// **参数解释：** 待设置记录集ID列表。该字段为字符串数组，每个元素为一条记录集ID。 获取方式：通过查询租户记录集列表（ListRecordSetsWithLine）接口获取。 **约束限制：** 最多支持50个。
	RecordsetIds []string `json:"recordset_ids"`
}

func (o BatchSetRecordSetsStatusRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchSetRecordSetsStatusRequestBody struct{}"
	}

	return strings.Join([]string{"BatchSetRecordSetsStatusRequestBody", string(data)}, " ")
}
