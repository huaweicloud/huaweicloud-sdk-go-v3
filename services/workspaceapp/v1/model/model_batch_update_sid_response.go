package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchUpdateSidResponse Response Object
type BatchUpdateSidResponse struct {

	// 任务ID。
	JobId          *string `json:"job_id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o BatchUpdateSidResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchUpdateSidResponse struct{}"
	}

	return strings.Join([]string{"BatchUpdateSidResponse", string(data)}, " ")
}
