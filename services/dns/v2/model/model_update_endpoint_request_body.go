package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateEndpointRequestBody **参数解释：** 修改终端节点请求，包含待修改的终端节点名称及IP地址等信息。 **约束限制：** 不涉及。
type UpdateEndpointRequestBody struct {

	// **参数解释：** 终端节点名称。 **约束限制：** 不涉及。 **取值范围：** 1-64个字符，支持数字、字母、中文、_（下划线）、-（中划线）、.（点）。 **默认取值：** 不涉及。
	Name string `json:"name"`
}

func (o UpdateEndpointRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateEndpointRequestBody struct{}"
	}

	return strings.Join([]string{"UpdateEndpointRequestBody", string(data)}, " ")
}
