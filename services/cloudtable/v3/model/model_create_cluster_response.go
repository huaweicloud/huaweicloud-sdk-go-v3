package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateClusterResponse Response Object
type CreateClusterResponse struct {

	// **参数解释**：创建成功的集群ID。 **取值范围**：只能由英文字母、数字以及“-”组成，且长度为1-64个字符。
	ClusterId *string `json:"cluster_id,omitempty"`

	// **参数解释**：创建任务ID。 **取值范围**：只能由英文字母、数字组成，且长度为1-64个字符。
	JobId *string `json:"job_id,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o CreateClusterResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateClusterResponse struct{}"
	}

	return strings.Join([]string{"CreateClusterResponse", string(data)}, " ")
}
