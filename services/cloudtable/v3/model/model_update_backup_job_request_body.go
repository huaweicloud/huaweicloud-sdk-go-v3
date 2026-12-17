package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateBackupJobRequestBody 更新备份任务请求体。job_name 必填，其余字段未传时保留原值；任务类型创建后不可变更，仅 SCHEDULED 任务支持更新。
type UpdateBackupJobRequestBody struct {

	// **参数解释**：任务名称。 **约束限制**：必填，不允许空白；单次备份会用它作为备份名称。 **取值范围**：长度 1-128 个字符，只允许字母、数字、中文与 _ - .。 **默认取值**：不涉及。
	JobName string `json:"job_name"`

	// **参数解释**：要备份的数据库与对象列表。 **约束限制**：可选。不传表示集群级备份；只列库不带对象表示库级备份；带对象表示表级备份。 库数、单库表数分别受集群配置 backupMaxDatabasesSize（默认 2000）与 backupMaxTablesSize（默认 5000）约束。 **取值范围**：数组元素个数 0-2000。 **默认取值**：不涉及，缺省按集群级备份。
	DatabaseObjects *[]BackupDatabaseObject `json:"database_objects,omitempty"`

	// **参数解释**：备份任务的首次执行时间，精确到秒。 **约束限制**：任务类型为 SCHEDULED 时必填，ONE_TIME 时可省略。 **取值范围**：yyyy-MM-ddTHH:mm:ss， - 可带时区后缀 Z 或 ±HH:mm， - 建议带时区， - 例如 2026-11-19T10:00:00+08:00（北京时间 10 点）。 不带时区时按 UTC 解释，例如 2026-11-19T02:00:00 等于北京时间 2026-11-19T10:00:00。 **默认取值**：不涉及。
	StartTime *string `json:"start_time,omitempty"`

	// **参数解释**：执行间隔天数。 **约束限制**：SCHEDULED 必填且必须大于 0。 **取值范围**：1-999。 **默认取值**：不涉及。
	IntervalDays *int32 `json:"interval_days,omitempty"`

	// **参数解释**：备份保留数量。 **约束限制**：SCHEDULED 必填；仅对该任务生成的备份生效。 **取值范围**：1-100。 **默认取值**：不涉及。
	RetentionCount *int32 `json:"retention_count,omitempty"`

	// **参数解释**：任务是否启用。 **约束限制**：可选。true 按计划执行，false 暂停执行；更新时不传则保留原值。 **取值范围**：true、false。 **默认取值**：不涉及。
	IsEnabled *bool `json:"is_enabled,omitempty"`

	// **参数解释**：任务描述。 **约束限制**：可选。 **取值范围**：长度 0-255 个字符。 **默认取值**：不涉及。
	Description *string `json:"description,omitempty"`
}

func (o UpdateBackupJobRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateBackupJobRequestBody struct{}"
	}

	return strings.Join([]string{"UpdateBackupJobRequestBody", string(data)}, " ")
}
