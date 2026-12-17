package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowResourceFlavorRequest Request Object
type ShowResourceFlavorRequest struct {

	// **参数解释**：资源规格名称。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
	ResourceflavorName string `json:"resourceflavor_name"`

	// **参数解释**：使用该资源规格的资源池。 **约束限制**：可选。与nodePool参数配合使用，适用于A3资源规格。 **取值范围**：资源池id。 **默认取值**：不涉及。
	Pool *string `json:"pool,omitempty"`

	// **参数解释**：使用该资源规格的节点池。 **约束限制**：可选。与pool参数配合使用，适用于A3资源规格。 **取值范围**：节点池名称。 **默认取值**：不涉及。
	NodePool *string `json:"nodePool,omitempty"`
}

func (o ShowResourceFlavorRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowResourceFlavorRequest struct{}"
	}

	return strings.Join([]string{"ShowResourceFlavorRequest", string(data)}, " ")
}
