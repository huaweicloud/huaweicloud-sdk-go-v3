package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchStopProcessReqItem 终止进程请求项。
type BatchStopProcessReqItem struct {

	// 进程ID。
	Pid int64 `json:"pid"`

	// 进程启动时间，Unix时间戳，单位秒。用于精确定位进程，避免终止错误的进程。
	StartTime int64 `json:"start_time"`
}

func (o BatchStopProcessReqItem) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchStopProcessReqItem struct{}"
	}

	return strings.Join([]string{"BatchStopProcessReqItem", string(data)}, " ")
}
