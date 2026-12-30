package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteClusterResponse Response Object
type DeleteClusterResponse struct {

	// **参数解释**：删除任务ID，用于调用[查询任务状态](x-wc://file=zh-cn_topic_0000002809760214.html)接口跟踪删除进度。 **取值范围**：只能由英文字母和数字组成，且长度为1-64个字符。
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
