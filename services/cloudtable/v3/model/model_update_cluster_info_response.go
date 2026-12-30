package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateClusterInfoResponse Response Object
type UpdateClusterInfoResponse struct {

	// **参数解释**：本次修改操作的异步任务ID。 **取值范围**：只能由英文字母和数字组成，且长度为1-64个字符。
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
