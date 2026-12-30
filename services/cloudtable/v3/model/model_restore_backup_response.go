package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RestoreBackupResponse Response Object
type RestoreBackupResponse struct {

	// **参数解释**：恢复任务ID。 **取值范围**：由英文字母、数字以及“-”组成，且长度为1-64个字符。
	TaskId *string `json:"task_id,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o RestoreBackupResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RestoreBackupResponse struct{}"
	}

	return strings.Join([]string{"RestoreBackupResponse", string(data)}, " ")
}
