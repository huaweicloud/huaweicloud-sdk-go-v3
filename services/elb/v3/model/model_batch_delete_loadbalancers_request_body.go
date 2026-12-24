package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchDeleteLoadbalancersRequestBody This is a auto create Body Object
type BatchDeleteLoadbalancersRequestBody struct {

	// **参数解释**： 解绑后的游离pool是否被删除。 **约束限制**： 不涉及。 **取值范围**： - true：删除游离pool。 - false：不删除游离pool。 **默认取值**： false。
	UnboundedPool *bool `json:"unbounded_pool,omitempty"`

	// **参数解释**： 是否删除公网IP。 **约束限制**： 不涉及。 **取值范围**： - true：删除公网IP。 - false：不删除公网IP。 **默认取值**： false。
	PublicIp *bool `json:"public_ip,omitempty"`

	// **参数解释**： 待删除的负载均衡器id列表。 **约束限制**： 不涉及。 **取值范围**： 不涉及。 **默认取值**： 不涉及。
	LoadbalancerIds []string `json:"loadbalancer_ids"`
}

func (o BatchDeleteLoadbalancersRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteLoadbalancersRequestBody struct{}"
	}

	return strings.Join([]string{"BatchDeleteLoadbalancersRequestBody", string(data)}, " ")
}
