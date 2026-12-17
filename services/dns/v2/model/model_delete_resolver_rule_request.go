package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteResolverRuleRequest Request Object
type DeleteResolverRuleRequest struct {

	// **参数解释：** 转发规则ID。 获取方式：通过查询解析器转发规则列表（ListResolverRules）接口获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	ResolverruleId string `json:"resolverrule_id"`
}

func (o DeleteResolverRuleRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteResolverRuleRequest struct{}"
	}

	return strings.Join([]string{"DeleteResolverRuleRequest", string(data)}, " ")
}
