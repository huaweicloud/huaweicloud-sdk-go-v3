package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// AliasTargetReq **参数解释：** 别名记录，用于将当前记录集指向其他云服务的域名，由resource_type（资源服务类型）和resource_domain_name（对应服务下的域名）组成。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
type AliasTargetReq struct {

	// **参数解释：** 资源服务类型，支持别名记录的服务。 **约束限制：** 不涉及。 **取值范围：** - cloudsite：企业门户 - waf：Web应用防火墙  **默认取值：** 不涉及。
	ResourceType *string `json:"resource_type,omitempty"`

	// **参数解释：** 对应服务下的域名，由各服务提供。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	ResourceDomainName *string `json:"resource_domain_name,omitempty"`
}

func (o AliasTargetReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AliasTargetReq struct{}"
	}

	return strings.Join([]string{"AliasTargetReq", string(data)}, " ")
}
