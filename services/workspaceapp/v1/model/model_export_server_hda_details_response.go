package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ExportServerHdaDetailsResponse Response Object
type ExportServerHdaDetailsResponse struct {

	// 导出任务ID，可用于查询导出任务状态。
	TaskId         *string `json:"task_id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ExportServerHdaDetailsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ExportServerHdaDetailsResponse struct{}"
	}

	return strings.Join([]string{"ExportServerHdaDetailsResponse", string(data)}, " ")
}
