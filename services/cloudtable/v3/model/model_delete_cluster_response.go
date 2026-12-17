package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteClusterResponse Response Object
type DeleteClusterResponse struct {

	// **参数解释**：删除任务 ID，用于调用「查询任务状态」接口跟踪删除进度。 **约束限制**：不涉及。 **取值范围**：长度 1-64 的字符，仅包含字母、数字、下划线和中划线。 **默认取值**：无。
	JobId *string `json:"job_id,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o DeleteClusterResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteClusterResponse struct{}"
	}

	return strings.Join([]string{"DeleteClusterResponse", string(data)}, " ")
}
