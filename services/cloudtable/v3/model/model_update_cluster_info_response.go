package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateClusterInfoResponse Response Object
type UpdateClusterInfoResponse struct {

	// **参数解释**：本次修改操作的异步任务 ID。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符，仅包含字母、数字、下划线与中划线。 **默认取值**：不涉及。
	JobId *string `json:"job_id,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o UpdateClusterInfoResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateClusterInfoResponse struct{}"
	}

	return strings.Join([]string{"UpdateClusterInfoResponse", string(data)}, " ")
}
