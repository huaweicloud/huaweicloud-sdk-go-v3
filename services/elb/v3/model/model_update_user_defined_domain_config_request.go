package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateUserDefinedDomainConfigRequest Request Object
type UpdateUserDefinedDomainConfigRequest struct {

	// **参数解释**： 负载均衡器ID。获取方式请参见[查询负载均衡器列表](ListLoadBalancers.xml)。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	LoadbalancerId string `json:"loadbalancer_id"`

	Body *UpdateUserDefinedDomainConfigRequestBody `json:"body,omitempty"`
}

func (o UpdateUserDefinedDomainConfigRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateUserDefinedDomainConfigRequest struct{}"
	}

	return strings.Join([]string{"UpdateUserDefinedDomainConfigRequest", string(data)}, " ")
}
