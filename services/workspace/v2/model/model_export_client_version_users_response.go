package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ExportClientVersionUsersResponse Response Object
type ExportClientVersionUsersResponse struct {

	// 导出任务id。
	TaskId         *string `json:"task_id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ExportClientVersionUsersResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ExportClientVersionUsersResponse struct{}"
	}

	return strings.Join([]string{"ExportClientVersionUsersResponse", string(data)}, " ")
}
