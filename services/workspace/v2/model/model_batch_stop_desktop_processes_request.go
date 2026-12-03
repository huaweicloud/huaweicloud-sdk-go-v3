package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchStopDesktopProcessesRequest Request Object
type BatchStopDesktopProcessesRequest struct {

	// 桌面ID。
	DesktopId string `json:"desktop_id"`

	Body *BatchStopDesktopProcessesReq `json:"body,omitempty"`
}

func (o BatchStopDesktopProcessesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchStopDesktopProcessesRequest struct{}"
	}

	return strings.Join([]string{"BatchStopDesktopProcessesRequest", string(data)}, " ")
}
