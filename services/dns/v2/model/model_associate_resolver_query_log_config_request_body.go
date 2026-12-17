package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// AssociateResolverQueryLogConfigRequestBody **参数解释：** 解析器访问日志关联或解关联VPC请求，包含待关联或解关联的VPC信息。 **约束限制：** 不涉及。
type AssociateResolverQueryLogConfigRequestBody struct {
	Vpc *Vpc `json:"vpc"`
}

func (o AssociateResolverQueryLogConfigRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AssociateResolverQueryLogConfigRequestBody struct{}"
	}

	return strings.Join([]string{"AssociateResolverQueryLogConfigRequestBody", string(data)}, " ")
}
