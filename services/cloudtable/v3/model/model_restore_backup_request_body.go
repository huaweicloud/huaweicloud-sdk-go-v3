package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RestoreBackupRequestBody 恢复备份请求体。
type RestoreBackupRequestBody struct {

	// **参数解释**：恢复的目标集群ID。 **约束限制**：可选。不传时恢复到路径参数指定的集群；传入其他集群时，目标集群须处于 ACTIVE 状态、引擎与版本同备份一致，且调用方须具备该集群的操作权限。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及，缺省为路径参数中的集群。
	ClusterId *string `json:"cluster_id,omitempty"`

	// **参数解释**：库表恢复映射列表。 **约束限制**：可选。不传时按备份内的库表全量恢复；传入时每个源库必须在备份中存在，每个源表必须在该库的备份对象中存在； 一次恢复的库数、单库表数分别受集群配置 backupMaxDatabasesSize（默认 2000）与 backupMaxTablesSize（默认 5000）约束。 **取值范围**：数组元素个数 0-2000。 **默认取值**：不涉及，缺省恢复备份内的全部库表。
	DatabaseMappings *[]BackupDatabaseMapping `json:"database_mappings,omitempty"`
}

func (o RestoreBackupRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RestoreBackupRequestBody struct{}"
	}

	return strings.Join([]string{"RestoreBackupRequestBody", string(data)}, " ")
}
