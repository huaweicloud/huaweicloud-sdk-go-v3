package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListHypernodeTypesResponse Response Object
type ListHypernodeTypesResponse struct {

	// **参数解释**: 当前用户可见的超节点规格列表，列表元素为超节点规格对象。 **取值范围**: 不涉及。
	HypernodeTypes *[]HypernodeType `json:"hypernode_types,omitempty"`

	PageInfo       *PageInfo `json:"page_info,omitempty"`
	HttpStatusCode int       `json:"-"`
}

func (o ListHypernodeTypesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListHypernodeTypesResponse struct{}"
	}

	return strings.Join([]string{"ListHypernodeTypesResponse", string(data)}, " ")
}
