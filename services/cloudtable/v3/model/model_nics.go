package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// Nics **参数解释**：集群所在的网络信息以及安全组信息。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type Nics struct {

	// **参数解释**：子网ID。 **约束限制**：不涉及 **取值范围**：必须为UUID，且子网CIDR需落在所选VPC内。 **默认取值**：不涉及
	NetId string `json:"net_id"`

	// **参数解释**：安全组ID。 **约束限制**：不涉及 **取值范围**：必须为UUID。 **默认取值**：不涉及
	SecurityGroupId string `json:"security_group_id"`
}

func (o Nics) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Nics struct{}"
	}

	return strings.Join([]string{"Nics", string(data)}, " ")
}
