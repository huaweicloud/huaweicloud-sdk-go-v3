package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// Subnet 子网信息。
type Subnet struct {

	// **参数解释**：子网的cidr。 **约束限制**：子网cidr必须包含在网络cidr或某个扩展网段内。 **取值范围**：不涉及。
	Cidr string `json:"cidr"`

	// **参数解释**：子网的名称。 **约束限制**：只能包含4-64个字符，以小写字母或数字开头，可包含中划线，不能以中划线结尾。 **取值范围**：不涉及。
	Name string `json:"name"`

	// **参数解释**：子网类型。 **取值范围**：可选值如下： - 空：普通子网 - baremetal-dedicated：裸金属专用子网 - clouddcn：CloudDCN子网
	Type *string `json:"type,omitempty"`

	// **参数解释**：子网的备注信息，用于描述子网的使用场景。 **取值范围**：不涉及。
	Remark *string `json:"remark,omitempty"`
}

func (o Subnet) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Subnet struct{}"
	}

	return strings.Join([]string{"Subnet", string(data)}, " ")
}
