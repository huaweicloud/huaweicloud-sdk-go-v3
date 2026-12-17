package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// Nics 集群所在的网络信息以及安全组信息。
type Nics struct {

	// **参数解释**：子网ID。 **约束限制**：必选，不允许空白；须为 UUID，且子网 CIDR 需落在所选 VPC 内。 **取值范围**：UUID 字符串。 **默认取值**：不涉及。
	NetId string `json:"net_id"`

	// **参数解释**：安全组ID。 **约束限制**：必选，不允许空白；须为 UUID。 **取值范围**：UUID 字符串。 **默认取值**：不涉及。
	SecurityGroupId string `json:"security_group_id"`
}

func (o Nics) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Nics struct{}"
	}

	return strings.Join([]string{"Nics", string(data)}, " ")
}
