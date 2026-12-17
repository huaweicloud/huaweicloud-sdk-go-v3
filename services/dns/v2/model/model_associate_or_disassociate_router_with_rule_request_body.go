package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// AssociateOrDisassociateRouterWithRuleRequestBody **参数解释：** 解析器转发规则关联或解关联VPC请求，包含待关联或解关联的VPC（Router）信息。 **约束限制：** 不涉及。
type AssociateOrDisassociateRouterWithRuleRequestBody struct {
	Router *RouterForRule `json:"router"`
}

func (o AssociateOrDisassociateRouterWithRuleRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AssociateOrDisassociateRouterWithRuleRequestBody struct{}"
	}

	return strings.Join([]string{"AssociateOrDisassociateRouterWithRuleRequestBody", string(data)}, " ")
}
