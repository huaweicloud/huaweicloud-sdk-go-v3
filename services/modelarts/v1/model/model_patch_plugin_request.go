package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// PatchPluginRequest Request Object
type PatchPluginRequest struct {

	// **参数解释**：资源池名称。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
	PoolName string `json:"pool_name"`

	// **参数解释**：插件模板名称。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
	TemplateName string `json:"template_name"`

	Body *PatchPluginRequestBody `json:"body,omitempty"`
}

func (o PatchPluginRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "PatchPluginRequest struct{}"
	}

	return strings.Join([]string{"PatchPluginRequest", string(data)}, " ")
}
