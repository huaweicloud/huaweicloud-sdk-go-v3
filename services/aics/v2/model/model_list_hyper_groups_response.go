package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListHyperGroupsResponse Response Object
type ListHyperGroupsResponse struct {
	PageInfo *PageInfo `json:"page_info,omitempty"`

	// **参数解释**: 超节点组列表。
	HyperGroups    *[]HyperGroup `json:"hyper_groups,omitempty"`
	HttpStatusCode int           `json:"-"`
}

func (o ListHyperGroupsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListHyperGroupsResponse struct{}"
	}

	return strings.Join([]string{"ListHyperGroupsResponse", string(data)}, " ")
}
