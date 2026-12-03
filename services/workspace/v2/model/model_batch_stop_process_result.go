package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchStopProcessResult 终止进程结果。
type BatchStopProcessResult struct {

	// 进程ID。
	Pid *int64 `json:"pid,omitempty"`

	// 进程名称。
	Name *string `json:"name,omitempty"`

	// 是否终止成功。
	Success *bool `json:"success,omitempty"`

	// 终止结果描述，成功时为OK，失败时为错误描述。
	Message *string `json:"message,omitempty"`
}

func (o BatchStopProcessResult) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchStopProcessResult struct{}"
	}

	return strings.Join([]string{"BatchStopProcessResult", string(data)}, " ")
}
