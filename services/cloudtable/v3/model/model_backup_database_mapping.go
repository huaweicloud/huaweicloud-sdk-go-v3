package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BackupDatabaseMapping 数据库映射
type BackupDatabaseMapping struct {

	// **参数解释**：源数据库名称，恢复时按名称在备份包含的数据库中匹配。 **约束限制**：必选；必须存在于该备份的数据库集合中，否则返回参数错误。 **取值范围**：长度 1-255 个字符，须与备份中的库名完全一致。 **默认取值**：不涉及。
	DatabaseName string `json:"database_name"`

	// **参数解释**：恢复后的目标数据库名称，用于恢复时改名。 **约束限制**：可选；为空时沿用源数据库名。 **取值范围**：长度 1-256 个字符，匹配正则 ^[a-zA-Z_][a-zA-Z0-9_~!@#$%^&<>=+-]{0,255}$。 **默认取值**：不涉及，缺省使用源数据库名。
	TargetDatabase *string `json:"target_database,omitempty"`

	// **参数解释**：该库内需要恢复的对象映射列表。 **约束限制**：可选；为空表示恢复该库下全部对象，非空时每个对象名必须在备份中存在。 **取值范围**：数组元素个数 0-100000，实际上限受集群配置约束，默认上限为 5000。 **默认取值**：不涉及，未传时恢复整库。
	Objects *[]BackupObjectMapping `json:"objects,omitempty"`
}

func (o BackupDatabaseMapping) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BackupDatabaseMapping struct{}"
	}

	return strings.Join([]string{"BackupDatabaseMapping", string(data)}, " ")
}
