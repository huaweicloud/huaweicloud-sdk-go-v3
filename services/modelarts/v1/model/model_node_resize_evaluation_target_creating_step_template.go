package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NodeResizeEvaluationTargetCreatingStepTemplate **参数解释**：超节点可选的目标规格步长信息。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type NodeResizeEvaluationTargetCreatingStepTemplate struct {

	// **参数解释**：超节点的规格。 **取值范围**：不涉及。
	Flavor string `json:"flavor"`

	// **参数解释**：超节点的步长信息。
	CreatingSteps []SuperCreatingStep `json:"creatingSteps"`
}

func (o NodeResizeEvaluationTargetCreatingStepTemplate) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NodeResizeEvaluationTargetCreatingStepTemplate struct{}"
	}

	return strings.Join([]string{"NodeResizeEvaluationTargetCreatingStepTemplate", string(data)}, " ")
}
