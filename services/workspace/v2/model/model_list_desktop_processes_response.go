package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListDesktopProcessesResponse Response Object
type ListDesktopProcessesResponse struct {

	// 进程总数。
	TotalCount *int32 `json:"total_count,omitempty"`

	// 桌面实时进程列表。
	Processes      *[]DesktopProcessInfo `json:"processes,omitempty"`
	HttpStatusCode int                   `json:"-"`
}

func (o ListDesktopProcessesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListDesktopProcessesResponse struct{}"
	}

	return strings.Join([]string{"ListDesktopProcessesResponse", string(data)}, " ")
}
