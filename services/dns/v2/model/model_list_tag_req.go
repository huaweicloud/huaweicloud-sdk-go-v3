package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListTagReq **参数解释：** 使用标签查询资源实例的请求体，包含标签过滤条件、分页参数及操作类型。 **约束限制：** 不涉及。
type ListTagReq struct {

	// **参数解释：** 包含标签。 该字段为数组，每个元素包含标签键和标签值，用于资源标签的分类管理与筛选。 **约束限制：** 最多包含10个key，每个key下面的value最多10个，结构体不能缺失，key不能为空或者空字符串。Key不能重复，同一个key中values不能重复。
	Tags *[]TagValuesReq `json:"tags,omitempty"`

	// **参数解释：** 包含任意标签。 该字段为数组，每个元素包含标签键和标签值数组，用于按\"任意匹配\"筛选含指定任意标签的资源。 **约束限制：** 最多包含10个key，每个key下面的value最多10个，结构体不能缺失，key不能为空或者空字符串。Key不能重复，同一个key中values不能重复。
	TagsAny *[]TagValuesReq `json:"tags_any,omitempty"`

	// **参数解释：** 不包含标签。 该字段为数组，每个元素包含标签键和标签值数组，用于反向筛选不含指定全部标签的资源。 **约束限制：** 最多包含10个key，每个key下面的value最多10个，结构体不能缺失，key不能为空或者空字符串。Key不能重复，同一个key中values不能重复。
	NotTags *[]TagValuesReq `json:"not_tags,omitempty"`

	// **参数解释：** 不包含任意标签。 该字段为数组，每个元素包含标签键和标签值数组，用于按\"任意匹配\"反向筛选不含指定任意标签的资源。 **约束限制：** 最多包含10个key，每个key下面的value最多10个，结构体不能缺失，key不能为空或者空字符串。Key不能重复，同一个key中values不能重复。
	NotTagsAny *[]TagValuesReq `json:"not_tags_any,omitempty"`

	// **参数解释：** 分页查询时配置每页返回的资源个数。 **约束限制：** 如果action为count时，无此参数。 **取值范围：** 1~1000。 **默认取值：** 1000（action为filter时）。
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释：** 分页查询起始偏移量，表示从偏移量的下一个资源开始查询。 **约束限制：** - 查询第一页数据时，不需要传入此参数。 - 查询后续页码数据时，将查询前一页数据时响应体中的值带入此参数。 - 如果action为filter时，默认为0，必须为数字，不能为负数。如果action为count时，无此参数。  **取值范围：** 0~2147483647。 **默认取值：** 0
	Offset *int32 `json:"offset,omitempty"`

	// **参数解释：** 操作标识（区分大小写）。 **约束限制：** 不涉及。 **取值范围：** - filter：分页过滤查询 - count：查询总条数  **默认取值：** 不涉及。
	Action string `json:"action"`

	// **参数解释：** 搜索字段。key为要匹配的字段，value为匹配的值。 该字段为数组，每个元素包含待匹配的字段名及匹配值。 **约束限制：** 如果value为空字符串则精确匹配，否则模糊匹配。
	Matches *[]Match `json:"matches,omitempty"`
}

func (o ListTagReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListTagReq struct{}"
	}

	return strings.Join([]string{"ListTagReq", string(data)}, " ")
}
