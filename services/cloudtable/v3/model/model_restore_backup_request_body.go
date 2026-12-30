package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RestoreBackupRequestBody **参数解释**：恢复备份请求体。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type RestoreBackupRequestBody struct {

	// **参数解释**：恢复的目标集群ID。 **约束限制**：不传时恢复到路径参数指定的集群。传入其他集群时，目标集群需处于ACTIVE状态、引擎与版本同备份一致，且调用方需具备该集群的操作权限。 **取值范围**：只能由英文字母、数字及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	ClusterId *string `json:"cluster_id,omitempty"`

	// **参数解释**：库表恢复映射列表。 **约束限制**：不传时按备份内的库表全量恢复。传入时每个源库必须在备份中存在，每个源表必须在该库的备份对象中存在。 **取值范围**：数组元素个数0-2000。 **默认取值**：不涉及
	DatabaseMappings *[]BackupDatabaseMapping `json:"database_mappings,omitempty"`
}

func (o RestoreBackupRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RestoreBackupRequestBody struct{}"
	}

	return strings.Join([]string{"RestoreBackupRequestBody", string(data)}, " ")
}
