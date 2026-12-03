package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchStopDesktopProcessesReq 批量终止桌面进程请求体。
type BatchStopDesktopProcessesReq struct {

	// 终止桌面进程列表。
	ProcessList *[]BatchStopProcessReqItem `json:"process_list,omitempty"`
}

func (o BatchStopDesktopProcessesReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchStopDesktopProcessesReq struct{}"
	}

	return strings.Join([]string{"BatchStopDesktopProcessesReq", string(data)}, " ")
}
