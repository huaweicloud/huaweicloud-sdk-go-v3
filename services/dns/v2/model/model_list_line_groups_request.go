package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListLineGroupsRequest Request Object
type ListLineGroupsRequest struct {

	// **参数解释：** 线路分组ID。 模糊匹配。 获取方式：通过查询线路分组列表（ListLineGroups）接口获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	LineId *string `json:"line_id,omitempty"`

	// **参数解释：** 线路分组名称。 模糊匹配。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Name *string `json:"name,omitempty"`

	// **参数解释：** 分页查询时配置每页返回的资源个数。 **约束限制：** 不涉及。 **取值范围：** 0~500，取值一般为10、20、50。 **默认取值：** 500
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释：** 分页查询起始偏移量，表示从偏移量的下一个资源开始查询。 **约束限制：** 与limit参数配合实现分页查询。 **取值范围：** 0~2147483647。 **默认取值：** 0
	Offset *int32 `json:"offset,omitempty"`
}

func (o ListLineGroupsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListLineGroupsRequest struct{}"
	}

	return strings.Join([]string{"ListLineGroupsRequest", string(data)}, " ")
}
