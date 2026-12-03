package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListNodeTagsResponse Response Object
type ListNodeTagsResponse struct {

	// **参数解释**: 资源实例上绑定的全部用户标签。 **取值范围**: 不涉及。
	Tags           *[]TagKv `json:"tags,omitempty"`
	HttpStatusCode int      `json:"-"`
}

func (o ListNodeTagsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListNodeTagsResponse struct{}"
	}

	return strings.Join([]string{"ListNodeTagsResponse", string(data)}, " ")
}
