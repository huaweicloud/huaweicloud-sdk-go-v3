package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// AddClusterDiskResponse Response Object
type AddClusterDiskResponse struct {

	// **参数解释**：任务ID。 **取值范围**：只能由英文字母、数字组成，且长度为1-64个字符。
	JobId *string `json:"job_id,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o AddClusterDiskResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AddClusterDiskResponse struct{}"
	}

	return strings.Join([]string{"AddClusterDiskResponse", string(data)}, " ")
}
