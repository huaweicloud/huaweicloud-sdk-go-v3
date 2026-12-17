package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchUpdatePublicRecordsetsTaskRequestBody **参数解释：** 批量修改公网记录集任务请求，包含域名列表、过滤条件及待修改信息。 **约束限制：** 不涉及。
type BatchUpdatePublicRecordsetsTaskRequestBody struct {

	// **参数解释：** 托管该记录的域名。 该字段为字符串数组，每个元素为一个公网域名名称。 **约束限制：** 不涉及。
	ZoneNames []string `json:"zone_names"`

	Filter *BatchUpdatePublicRecordsetsFilter `json:"filter"`

	UpdateInfo *BatchUpdatePublicRecordsetsUpdateValue `json:"update_info"`
}

func (o BatchUpdatePublicRecordsetsTaskRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchUpdatePublicRecordsetsTaskRequestBody struct{}"
	}

	return strings.Join([]string{"BatchUpdatePublicRecordsetsTaskRequestBody", string(data)}, " ")
}
