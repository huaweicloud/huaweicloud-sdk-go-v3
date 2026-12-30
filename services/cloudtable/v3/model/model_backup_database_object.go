package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BackupDatabaseObject **参数解释**：备份数据库对象 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type BackupDatabaseObject struct {

	// **参数解释**：数据库名称，创建备份任务时用于指定要备份的库。 **约束限制**：不涉及 **取值范围**：长度为1-256个字符，以字母或下划线开头，且第二个字符为字母或数字，后续字符允许：字母、数字、下划线，以及特殊字符 - ~ ! @ # $ % ^ & < > = +，需为集群中实际存在的库名。 **默认取值**：不涉及
	DatabaseName string `json:"database_name"`

	// **参数解释**：该库内需要备份的对象列表。 **约束限制**：为空表示备份整库。 **取值范围**：数组元素个数0-5000。 **默认取值**：不涉及，缺省备份整库。
	Objects *[]BackupObject `json:"objects,omitempty"`
}

func (o BackupDatabaseObject) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BackupDatabaseObject struct{}"
	}

	return strings.Join([]string{"BackupDatabaseObject", string(data)}, " ")
}
