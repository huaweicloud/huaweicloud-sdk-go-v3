package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListNodeHealthResponse Response Object
type ListNodeHealthResponse struct {

	// **参数解释**: 节点健康状态列表。 **取值范围**: 不涉及。
	NodeHealth *[]NodeHealthView `json:"node_health,omitempty"`

	PageInfo       *PageInfo `json:"page_info,omitempty"`
	HttpStatusCode int       `json:"-"`
}

func (o ListNodeHealthResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListNodeHealthResponse struct{}"
	}

	return strings.Join([]string{"ListNodeHealthResponse", string(data)}, " ")
}
