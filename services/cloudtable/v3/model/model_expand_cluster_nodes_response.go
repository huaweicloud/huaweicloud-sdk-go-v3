package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ExpandClusterNodesResponse Response Object
type ExpandClusterNodesResponse struct {

	// **参数解释**：任务ID。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
	JobId *string `json:"job_id,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ExpandClusterNodesResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ExpandClusterNodesResponse struct{}"
	}

	return strings.Join([]string{"ExpandClusterNodesResponse", string(data)}, " ")
}
