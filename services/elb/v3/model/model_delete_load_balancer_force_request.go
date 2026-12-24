package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteLoadBalancerForceRequest Request Object
type DeleteLoadBalancerForceRequest struct {

	// **参数解释**： 负载均衡器ID。获取方式请参见[查询负载均衡器列表](ListLoadBalancers.xml)。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	LoadbalancerId string `json:"loadbalancer_id"`
}

func (o DeleteLoadBalancerForceRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteLoadBalancerForceRequest struct{}"
	}

	return strings.Join([]string{"DeleteLoadBalancerForceRequest", string(data)}, " ")
}
