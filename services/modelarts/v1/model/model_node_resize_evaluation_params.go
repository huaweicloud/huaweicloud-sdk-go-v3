package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NodeResizeEvaluationParams 节点规格变更参数
type NodeResizeEvaluationParams struct {

	// **参数解释**：节点池id。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
	NodePool *string `json:"nodePool,omitempty"`

	// **参数解释**：超节点的规格。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
	Flavor *string `json:"flavor,omitempty"`

	CreatingStep *SuperCreatingStep `json:"creatingStep,omitempty"`
}

func (o NodeResizeEvaluationParams) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NodeResizeEvaluationParams struct{}"
	}

	return strings.Join([]string{"NodeResizeEvaluationParams", string(data)}, " ")
}
