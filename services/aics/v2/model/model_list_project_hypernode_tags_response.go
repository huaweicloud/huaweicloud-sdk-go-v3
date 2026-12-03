package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListProjectHypernodeTagsResponse Response Object
type ListProjectHypernodeTagsResponse struct {

	// **参数解释**: 项目中出现过的不同标签键的数量。 **取值范围**: 大于等于 0 的整数。
	TotalCount *int32 `json:"total_count,omitempty"`

	// **参数解释**: 按标签键聚合后的标签列表，每项包含一个键及其在项目内出现过的全部取值。 **取值范围**: 不涉及。
	Tags           *[]ProjectTag `json:"tags,omitempty"`
	HttpStatusCode int           `json:"-"`
}

func (o ListProjectHypernodeTagsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListProjectHypernodeTagsResponse struct{}"
	}

	return strings.Join([]string{"ListProjectHypernodeTagsResponse", string(data)}, " ")
}
