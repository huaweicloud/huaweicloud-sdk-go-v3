package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// InterfaceAttachRequestBody **参数解释** : 绑定网卡请求体。 **约束限制** : 支持两种模式（互斥，只能选择其中一种模式）： - 模式一：传入port_id，挂载已有port - 模式二：传入subnet_id字段，其余port_name, security_groups, ip_address非必选参数，自动创建port并挂载 **取值范围** : 不涉及。 **默认取值** : 不涉及。
type InterfaceAttachRequestBody struct {

	// **参数解释** : 网卡ID（预先创建的port）。 **约束限制** : 与模式二互斥。 **取值范围** : UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值** : 不涉及。
	PortId *string `json:"port_id,omitempty"`

	// **参数解释** : 网卡名称。 **约束限制** : 与模式一互斥。 **取值范围** : 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **默认取值** : 不涉及。
	PortName *string `json:"port_name,omitempty"`

	// **参数解释** : 子网ID，指定创建port所在的子网。 **约束限制** : 与模式一互斥。 **取值范围** : UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值** : 不涉及。
	SubnetId *string `json:"subnet_id,omitempty"`

	// **参数解释** : 指定的IP地址，不指定时由系统自动分配。 **约束限制** : 与模式一互斥。IPv4或IPv6地址；空串或不传时由系统自动分配，格式由服务端校验。 **取值范围** : 仅允许十六进制数字、冒号和点组成的IP字面量，长度不超过45。 **默认取值** : 不涉及。
	IpAddress *string `json:"ip_address,omitempty"`

	// **参数解释** : 安全组ID列表。 **约束限制** : 最多100个，与模式一互斥。 **取值范围** : 不涉及。 **默认取值** : 不涉及。
	SecurityGroups *[]string `json:"security_groups,omitempty"`

	// **参数解释** : 是否启用UBoE。 **约束限制** : 与port_id互斥。 **取值范围** :  - true - false - \"True\" - \"False\" - \"true\" - \"false\" - \"TRUE\" - \"FALSE\"  **默认取值** : 不涉及。
	UboeEnable *bool `json:"uboe_enable,omitempty"`
}

func (o InterfaceAttachRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "InterfaceAttachRequestBody struct{}"
	}

	return strings.Join([]string{"InterfaceAttachRequestBody", string(data)}, " ")
}
