package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListHypernodeTagsResponse Response Object
type ListHypernodeTagsResponse struct {

	// **参数解释**: 资源实例上绑定的全部用户标签。 **取值范围**: 不涉及。
	Tags           *[]TagKv `json:"tags,omitempty"`
	HttpStatusCode int      `json:"-"`
}

func (o ListHypernodeTagsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListHypernodeTagsResponse struct{}"
	}

	return strings.Join([]string{"ListHypernodeTagsResponse", string(data)}, " ")
}
