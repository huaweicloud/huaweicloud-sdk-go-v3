package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeletePublicRecordsetsTaskRequestBody **参数解释：** 批量删除公网记录集任务请求，包含域名列表及记录集名称前缀。 **约束限制：** 不涉及。
type BatchDeletePublicRecordsetsTaskRequestBody struct {

	// **参数解释：** 托管该记录的域名。 该字段为字符串数组，每个元素为一个公网域名名称。 **约束限制：** 不涉及。
	ZoneNames []string `json:"zone_names"`

	// **参数解释：** 主机记录。 该字段为字符串数组，每个元素为记录集名称的前缀，用于批量匹配以该前缀开头的记录集。 **约束限制：** 不涉及。
	RecordsetNamePrefixes []string `json:"recordset_name_prefixes"`
}

func (o BatchDeletePublicRecordsetsTaskRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeletePublicRecordsetsTaskRequestBody struct{}"
	}

	return strings.Join([]string{"BatchDeletePublicRecordsetsTaskRequestBody", string(data)}, " ")
}
