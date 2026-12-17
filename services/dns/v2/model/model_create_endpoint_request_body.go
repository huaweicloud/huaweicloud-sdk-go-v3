package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateEndpointRequestBody **参数解释：** 创建终端节点请求，包含终端节点名称、方向、所在区域及IP地址等信息。 **约束限制：** 不涉及。
type CreateEndpointRequestBody struct {

	// **参数解释：** 待创建的终端节点名称。 **约束限制：** 不涉及。 **取值范围：** 1-64个字符，支持数字、字母、中文、_（下划线）、-（中划线）、.（点）。 **默认取值：** 不涉及。
	Name string `json:"name"`

	// **参数解释：** 终端节点方向。 **约束限制：** 不涉及。 **取值范围：** - inbound：表示入站终端节点。 - outbound：表示出站终端节点。  **默认取值：** 不涉及。
	Direction string `json:"direction"`

	// **参数解释：** 当前子网所在的region。 获取方式：通过查询区域列表接口或参见地区和终端节点获取。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Region string `json:"region"`

	// **参数解释：** 终端节点的IP地址和子网信息。最少需要添加2个IP地址，最多可以添加6个IP地址。 该字段为数组，每个元素包含子网ID及IP地址。 **约束限制：** 不涉及。
	Ipaddresses []IpaddressInfo `json:"ipaddresses"`
}

func (o CreateEndpointRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateEndpointRequestBody struct{}"
	}

	return strings.Join([]string{"CreateEndpointRequestBody", string(data)}, " ")
}
