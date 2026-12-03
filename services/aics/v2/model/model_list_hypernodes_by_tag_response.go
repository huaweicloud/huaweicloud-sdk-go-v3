package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListHypernodesByTagResponse Response Object
type ListHypernodesByTagResponse struct {

	// **参数解释**: 满足过滤条件的资源实例总数。 **取值范围**: 大于等于 0 的整数。
	TotalCount *int32 `json:"total_count,omitempty"`

	// **参数解释**: 当前页的资源实例列表。 **取值范围**: 不涉及。
	Resources      *[]Resource `json:"resources,omitempty"`
	HttpStatusCode int         `json:"-"`
}

func (o ListHypernodesByTagResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListHypernodesByTagResponse struct{}"
	}

	return strings.Join([]string{"ListHypernodesByTagResponse", string(data)}, " ")
}
