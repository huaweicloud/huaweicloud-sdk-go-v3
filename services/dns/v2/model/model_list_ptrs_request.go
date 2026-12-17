package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListPtrsRequest Request Object
type ListPtrsRequest struct {

	// **参数解释：** 分页查询起始的资源ID，为空时为查询第一页。 获取方式：从上一页查询结果中最后一个资源的ID获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Marker *string `json:"marker,omitempty"`

	// **参数解释：** 分页查询时配置每页返回的资源个数。 **约束限制：** 不涉及。 **取值范围：** 0~500，取值一般为10、20、50。 **默认取值：** 500
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释：** 分页查询起始偏移量，表示从偏移量的下一个资源开始查询。 **约束限制：** 当设置marker不为空时，以marker为分页起始标识，offset不生效。 **取值范围：** 0~2147483647。 **默认取值：** 0
	Offset *int32 `json:"offset,omitempty"`

	// **参数解释：** 反向解析关联的企业项目ID。 获取方式：通过查询企业项目列表接口获取。 **约束限制：** 不涉及。 **取值范围：** 长度不超过36个字符。 **默认取值：** 不涉及。
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`

	// **参数解释：** 资源标签，包括标签键和标签值。 取值格式：key1,value1|key2,value2。该字段为字符串，按key1,value1|key2,value2格式表示多个标签，每个标签含key（标签键，必选）和value（标签值，可选），用于资源标签的分类管理与筛选。 **约束限制：** 多个标签之间用“|”分开，每个标签的键值用英文逗号“,”相隔。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Tags *string `json:"tags,omitempty"`

	// **参数解释：** 资源状态。 **约束限制：** 不涉及。 **取值范围：** - ACTIVE：正常 - PENDING_CREATE：创建中 - PENDING_UPDATE：更新中 - PENDING_DELETE：删除中 - PENDING_FREEZE：冻结中 - FREEZE：冻结 - ILLEGAL：违规冻结 - POLICE：公安冻结 - ERROR：失败  **默认取值：** 不涉及。
	Status *string `json:"status,omitempty"`

	// **参数解释：** 弹性公网IP类型。 **约束限制：** 不涉及。 **取值范围：** - publicip：弹性公网IP（EIP）  **默认取值：** 不涉及。
	ResourceType *string `json:"resource_type,omitempty"`
}

func (o ListPtrsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListPtrsRequest struct{}"
	}

	return strings.Join([]string{"ListPtrsRequest", string(data)}, " ")
}
