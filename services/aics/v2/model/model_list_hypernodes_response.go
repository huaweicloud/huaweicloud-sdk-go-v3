package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListHypernodesResponse Response Object
type ListHypernodesResponse struct {

	// **参数解释**: 超节点列表。 **取值范围**: 不涉及。
	Hypernodes *[]HypernodeResponseBody `json:"hypernodes,omitempty"`

	PageInfo       *PageInfo `json:"page_info,omitempty"`
	HttpStatusCode int       `json:"-"`
}

func (o ListHypernodesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListHypernodesResponse struct{}"
	}

	return strings.Join([]string{"ListHypernodesResponse", string(data)}, " ")
}
