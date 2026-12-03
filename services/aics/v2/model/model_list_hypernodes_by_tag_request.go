package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListHypernodesByTagRequest Request Object
type ListHypernodesByTagRequest struct {

	// **参数解释**: 分页大小，表示单次返回的最大资源实例条数。 **约束限制**: 不涉及。 **取值范围**: 1~100。 **默认取值**: 100。
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**: 分页偏移量，表示从满足条件的第几条结果开始返回。 **约束限制**: 从 0 开始计数；与 limit 组合使用实现分页。 **取值范围**: 大于等于 0 的整数。 **默认取值**: 0。
	Offset *int32 `json:"offset,omitempty"`

	Body *ResourceInstanceListQueryRequestBody `json:"body,omitempty"`
}

func (o ListHypernodesByTagRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListHypernodesByTagRequest struct{}"
	}

	return strings.Join([]string{"ListHypernodesByTagRequest", string(data)}, " ")
}
