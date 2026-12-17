package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowPluginRequest Request Object
type ShowPluginRequest struct {

	// **参数解释**：资源池名称。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
	PoolName string `json:"pool_name"`

	// **参数解释**：插件模板名称。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
	TemplateName string `json:"template_name"`

	// **参数解释**：若设置为true，获取插件实例的资源占用量。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
	Detail *string `json:"detail,omitempty"`
}

func (o ShowPluginRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowPluginRequest struct{}"
	}

	return strings.Join([]string{"ShowPluginRequest", string(data)}, " ")
}
