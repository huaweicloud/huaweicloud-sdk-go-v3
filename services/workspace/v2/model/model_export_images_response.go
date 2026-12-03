package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ExportImagesResponse Response Object
type ExportImagesResponse struct {

	// 导出任务ID。
	TaskId         *string `json:"task_id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ExportImagesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ExportImagesResponse struct{}"
	}

	return strings.Join([]string{"ExportImagesResponse", string(data)}, " ")
}
