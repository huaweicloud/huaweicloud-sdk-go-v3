package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchStopDesktopProcessesResponse Response Object
type BatchStopDesktopProcessesResponse struct {

	// 终止进程总数。
	Total *int32 `json:"total,omitempty"`

	// 终止成功数。
	SuccessCount *int32 `json:"success_count,omitempty"`

	// 终止失败数。
	FailCount *int32 `json:"fail_count,omitempty"`

	// 终止进程结果列表。
	Results        *[]BatchStopProcessResult `json:"results,omitempty"`
	HttpStatusCode int                       `json:"-"`
}

func (o BatchStopDesktopProcessesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchStopDesktopProcessesResponse struct{}"
	}

	return strings.Join([]string{"BatchStopDesktopProcessesResponse", string(data)}, " ")
}
