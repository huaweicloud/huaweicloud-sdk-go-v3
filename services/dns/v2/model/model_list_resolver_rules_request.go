package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListResolverRulesRequest Request Object
type ListResolverRulesRequest struct {

	// **参数解释：** 待查询的转发规则的域名。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	DomainName *string `json:"domain_name,omitempty"`

	// **参数解释：** 待查询的转发规则的名称。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Name *string `json:"name,omitempty"`

	// **参数解释：** 终端节点ID。 获取方式：通过查询终端节点列表（ListEndpoints）接口获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	EndpointId *string `json:"endpoint_id,omitempty"`

	// **参数解释：** 转发规则ID。 获取方式：通过查询解析器转发规则列表（ListResolverRules）接口获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Id *string `json:"id,omitempty"`

	// **参数解释：** 分页查询时配置每页返回的资源个数。 **约束限制：** 不涉及。 **取值范围：** 0~500。 **默认取值：** 500
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释：** 分页查询起始偏移量，表示从偏移量的下一个资源开始查询。 **约束限制：** 与limit参数配合实现分页查询；当同时设置marker时，以marker为分页起始标识，offset不生效。 **取值范围：** 0~2147483647。 **默认取值：** 0
	Offset *int32 `json:"offset,omitempty"`

	// **参数解释：** 分页查询的起始资源ID。 获取方式：从上一页查询结果中最后一个资源的ID获取。 - 查询第一页时，设置为空。 - 查询下一页时，设置为上一页最后一条资源的ID。  **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Marker *string `json:"marker,omitempty"`

	// **参数解释：** 查询共享状态的过滤条件，用于按资源归属筛选转发规则。 **约束限制：** - 当该参数传空或不传时，默认查询本账号创建的转发规则。 - 使用该参数可查询共享的转发规则列表或与ID（id）参数配合使用查询具体的转发规则。 - 使用该参数过滤时，仅支持以limit和marker参数进行分页查询。  **取值范围：** - sharedwithme：查询其他账号共享给本账号的转发规则。  **默认取值：** 不涉及。
	SharedStatus *string `json:"shared_status,omitempty"`
}

func (o ListResolverRulesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListResolverRulesRequest struct{}"
	}

	return strings.Join([]string{"ListResolverRulesRequest", string(data)}, " ")
}
