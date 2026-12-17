package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// SuperCreatingStep 批量创建信息。
type SuperCreatingStep struct {

	// **参数解释**：超节点的规模大小。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
	Step int32 `json:"step"`

	// **参数解释**：超节点的类型。 **约束限制**：不涉及。 **取值范围**：可选值如下： - hyperinstance：超节点。 **默认取值**：不涉及。
	Type string `json:"type"`
}

func (o SuperCreatingStep) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SuperCreatingStep struct{}"
	}

	return strings.Join([]string{"SuperCreatingStep", string(data)}, " ")
}
