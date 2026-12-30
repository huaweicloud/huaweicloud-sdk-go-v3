package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteBackupJobResponse Response Object
type DeleteBackupJobResponse struct {

	// **参数解释**：已删除的备份任务ID。 **取值范围**：由英文字母、数字以及“-”组成，且长度为1-64个字符。
	JobId *string `json:"job_id,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o DeleteBackupJobResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteBackupJobResponse struct{}"
	}

	return strings.Join([]string{"DeleteBackupJobResponse", string(data)}, " ")
}
