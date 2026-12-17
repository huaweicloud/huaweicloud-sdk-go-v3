package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeleteRecordSetsRequestBody **参数解释：** 批量删除记录集请求，包含域名类型及待删除的记录集ID列表。 **约束限制：** 不涉及。
type BatchDeleteRecordSetsRequestBody struct {

	// **参数解释：** 域名的类型。 **约束限制：** 不涉及。 **取值范围：** - public：公网域名 - private：内网域名  **默认取值：** 不涉及。
	ZoneType string `json:"zone_type"`

	// **参数解释：** 待删除的记录集ID列表。该字段为字符串数组，每个元素为一条记录集ID。 获取方式：通过查询租户记录集列表（ListRecordSetsWithLine）接口获取。 **约束限制：** 最多支持100个。
	RecordsetIds []string `json:"recordset_ids"`
}

func (o BatchDeleteRecordSetsRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteRecordSetsRequestBody struct{}"
	}

	return strings.Join([]string{"BatchDeleteRecordSetsRequestBody", string(data)}, " ")
}
