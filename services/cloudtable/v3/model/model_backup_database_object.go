package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BackupDatabaseObject 备份数据库对象
type BackupDatabaseObject struct {

	// **参数解释**：数据库名称。 **约束限制**：必选，创建备份任务时用于指定要备份的库；只列出库而不指定对象时备份范围记为 DATABASE。 **取值范围**：长度 1-64 个字符，须为集群中实际存在的库名，可从查询备份详情接口返回的 database_objects 中获取。 **默认取值**：不涉及。
	DatabaseName string `json:"database_name"`

	// **参数解释**：该库内需要备份的对象列表。 **约束限制**：可选；为空表示备份整库，任一库带对象时备份范围记为 TABLES。 **取值范围**：数组元素个数 0-100000，实际上限受集群配置约束，默认上限为 5000。 **默认取值**：不涉及，缺省备份整库。
	Objects *[]BackupObject `json:"objects,omitempty"`
}

func (o BackupDatabaseObject) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BackupDatabaseObject struct{}"
	}

	return strings.Join([]string{"BackupDatabaseObject", string(data)}, " ")
}
