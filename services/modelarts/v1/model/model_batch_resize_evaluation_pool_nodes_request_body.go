package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchResizeEvaluationPoolNodesRequestBody **参数解释**：批量校验超节点可扩缩容到的步长列表请求体 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type BatchResizeEvaluationPoolNodesRequestBody struct {

	// **参数解释**：待扩缩容评估的超节点信息。 **约束限制**：不涉及。
	Nodes []ResizeEvaluationNodeInfo `json:"nodes"`

	Source *NodeResizeEvaluationParams `json:"source"`
}

func (o BatchResizeEvaluationPoolNodesRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchResizeEvaluationPoolNodesRequestBody struct{}"
	}

	return strings.Join([]string{"BatchResizeEvaluationPoolNodesRequestBody", string(data)}, " ")
}
