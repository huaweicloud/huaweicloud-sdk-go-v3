package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ResizeEvaluationNodeInfo **参数解释**：待扩缩容评估的超节点的信息。 **约束限制**：batchUID不能为空。 **取值范围**：不涉及。 **默认取值**：不涉及。
type ResizeEvaluationNodeInfo struct {

	// **参数解释**：节点批次ID，批次变更时需要，可以从节点的os.modelarts.node/batch.uid标签中获取。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
	BatchUID string `json:"batchUID"`
}

func (o ResizeEvaluationNodeInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ResizeEvaluationNodeInfo struct{}"
	}

	return strings.Join([]string{"ResizeEvaluationNodeInfo", string(data)}, " ")
}
