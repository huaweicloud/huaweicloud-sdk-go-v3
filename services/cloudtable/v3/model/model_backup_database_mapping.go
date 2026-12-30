package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BackupDatabaseMapping **参数解释**：数据库映射 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type BackupDatabaseMapping struct {

	// **参数解释**：源数据库名称，恢复时按名称在备份包含的数据库中匹配。 **约束限制**：必须存在于该备份的数据库集合中，否则返回参数错误。 **取值范围**：长度1-255个字符，须与备份中的库名完全一致。 **默认取值**：不涉及
	DatabaseName string `json:"database_name"`

	// **参数解释**：恢复后的目标数据库名称，用于恢复时改名。 **约束限制**：可选；为空时沿用源数据库名。 **取值范围**：长度为1-256个字符，以字母或下划线开头，且第二个字符为字母或数字，后续字符允许：字母、数字、下划线，以及特殊字符 - ~ ! @ # $ % ^ & < > = +。 **默认取值**：不涉及
	TargetDatabase *string `json:"target_database,omitempty"`

	// **参数解释**：该库内需要恢复的对象映射列表。 **约束限制**：为空表示恢复该库下全部对象，非空时每个对象名必须在备份中存在。 **取值范围**：数组元素个数0-5000。 **默认取值**：不涉及
	Objects *[]BackupObjectMapping `json:"objects,omitempty"`
}

func (o BackupDatabaseMapping) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BackupDatabaseMapping struct{}"
	}

	return strings.Join([]string{"BackupDatabaseMapping", string(data)}, " ")
}
