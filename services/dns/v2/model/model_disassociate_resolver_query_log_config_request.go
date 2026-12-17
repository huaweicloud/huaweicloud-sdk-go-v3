package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DisassociateResolverQueryLogConfigRequest Request Object
type DisassociateResolverQueryLogConfigRequest struct {

	// **参数解释：** 访问日志ID，用于指定要操作的解析器访问日志配置，可用于查询配置详情、更新或删除配置、关联或取消关联VPC等操作。 获取方式：通过查询解析器访问日志配置列表接口获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Id string `json:"id"`

	Body *AssociateResolverQueryLogConfigRequestBody `json:"body,omitempty"`
}

func (o DisassociateResolverQueryLogConfigRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DisassociateResolverQueryLogConfigRequest struct{}"
	}

	return strings.Join([]string{"DisassociateResolverQueryLogConfigRequest", string(data)}, " ")
}
