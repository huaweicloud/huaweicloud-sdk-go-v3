package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchResizeEvaluatePoolNodesResponse Response Object
type BatchResizeEvaluatePoolNodesResponse struct {

	// **参数解释**：当前超节点可以纵向扩缩容到的资源规格步长列表。
	Targets        *[]NodeResizeEvaluationTargetCreatingStepTemplate `json:"targets,omitempty"`
	HttpStatusCode int                                               `json:"-"`
}

func (o BatchResizeEvaluatePoolNodesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchResizeEvaluatePoolNodesResponse struct{}"
	}

	return strings.Join([]string{"BatchResizeEvaluatePoolNodesResponse", string(data)}, " ")
}
