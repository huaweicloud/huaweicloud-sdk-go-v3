package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchResizeEvaluatePoolNodesRequest Request Object
type BatchResizeEvaluatePoolNodesRequest struct {

	// **参数解释**：资源池ID。取值资源池详情的metadata.name字段。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
	PoolName string `json:"pool_name"`

	Body *BatchResizeEvaluationPoolNodesRequestBody `json:"body,omitempty"`
}

func (o BatchResizeEvaluatePoolNodesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchResizeEvaluatePoolNodesRequest struct{}"
	}

	return strings.Join([]string{"BatchResizeEvaluatePoolNodesRequest", string(data)}, " ")
}
