package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListBackupRestoreTasksResponse Response Object
type ListBackupRestoreTasksResponse struct {

	// **参数解释**：备份恢复任务总数。 **取值范围**：大于等于0的整数。
	TotalCount *int32 `json:"total_count,omitempty"`

	// **参数解释**：备份恢复任务列表。 **取值范围**：不涉及
	Tasks *[]BackupRestoreTask `json:"tasks,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ListBackupRestoreTasksResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListBackupRestoreTasksResponse struct{}"
	}

	return strings.Join([]string{"ListBackupRestoreTasksResponse", string(data)}, " ")
}
