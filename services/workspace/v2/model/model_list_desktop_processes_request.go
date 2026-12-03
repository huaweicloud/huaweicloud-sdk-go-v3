package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListDesktopProcessesRequest Request Object
type ListDesktopProcessesRequest struct {

	// 桌面ID。
	DesktopId string `json:"desktop_id"`

	// 用于分页查询，查询的起始记录序号，从0开始。
	Offset *int32 `json:"offset,omitempty"`

	// 用于分页查询，取值范围0-1000，默认值500。
	Limit *int32 `json:"limit,omitempty"`
}

func (o ListDesktopProcessesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListDesktopProcessesRequest struct{}"
	}

	return strings.Join([]string{"ListDesktopProcessesRequest", string(data)}, " ")
}
