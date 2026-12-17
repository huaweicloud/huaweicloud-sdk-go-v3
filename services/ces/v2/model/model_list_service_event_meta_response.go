package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListServiceEventMetaResponse Response Object
type ListServiceEventMetaResponse struct {

	// **参数解释**： 云服务事件列表响应体，包含云服务系统事件的详细信息。
	SystemEvents *[]SystemEvent `json:"system_events,omitempty"`

	// **参数解释**： 查询记录总数。
	Count          *int32 `json:"count,omitempty"`
	HttpStatusCode int    `json:"-"`
}

func (o ListServiceEventMetaResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListServiceEventMetaResponse struct{}"
	}

	return strings.Join([]string{"ListServiceEventMetaResponse", string(data)}, " ")
}
