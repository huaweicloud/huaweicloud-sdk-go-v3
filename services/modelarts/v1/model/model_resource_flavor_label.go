package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ResourceFlavorLabel 资源规格的标签信息。
type ResourceFlavorLabel struct {

	// **参数解释**：资源规格支持作业类型，以“.”分割。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
	OsModelartsScope string `json:"os.modelarts/scope"`

	// **参数解释**：裸金属规格标志。true表示该规格是裸金属规格。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
	OsModelartsFlavorBaremetal *string `json:"os.modelarts.flavor/baremetal,omitempty"`

	// **参数解释**：是否含有本地盘标志。true表示该规格含有本地盘。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
	OsModelartsFlavorLocaldisk *string `json:"os.modelarts.flavor/localdisk,omitempty"`

	// **参数解释**：资源所属region。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
	OsModelartsRegion *string `json:"os.modelarts/region,omitempty"`

	// **参数解释**：该资源规格创建的节点间支持的跨参数面方案。 **约束限制**：不涉及。 **取值范围**：可选值如下： - tongtu：启用通途（SoftUB）协议实现跨物理集群之间的参数面数据传输。 **默认取值**：不涉及。
	OsModelartsFlavorXParameterPlane *string `json:"os.modelarts.flavor/XParameterPlane,omitempty"`
}

func (o ResourceFlavorLabel) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ResourceFlavorLabel struct{}"
	}

	return strings.Join([]string{"ResourceFlavorLabel", string(data)}, " ")
}
