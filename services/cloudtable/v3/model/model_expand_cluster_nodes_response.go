package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ExpandClusterNodesResponse Response Object
type ExpandClusterNodesResponse struct {

	// **参数解释**：任务ID。 **取值范围**：只能由英文字母、数字组成，且长度为1-64个字符。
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
