package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListBackupJobsResponse Response Object
type ListBackupJobsResponse struct {

	// **参数解释**：备份任务总数。 **取值范围**：大于等于0的整数。
	TotalCount *int64 `json:"total_count,omitempty"`

	// **参数解释**：备份任务列表。 **取值范围**：数组元素个数0-1024。
	BackupJobs *[]BackupJob `json:"backup_jobs,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ListBackupJobsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListBackupJobsResponse struct{}"
	}

	return strings.Join([]string{"ListBackupJobsResponse", string(data)}, " ")
}
