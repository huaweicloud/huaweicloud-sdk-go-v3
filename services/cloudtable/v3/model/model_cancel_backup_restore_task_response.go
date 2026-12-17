package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CancelBackupRestoreTaskResponse Response Object
type CancelBackupRestoreTaskResponse struct {
	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o CancelBackupRestoreTaskResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CancelBackupRestoreTaskResponse struct{}"
	}

	return strings.Join([]string{"CancelBackupRestoreTaskResponse", string(data)}, " ")
}
