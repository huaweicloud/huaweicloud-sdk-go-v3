package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowJobRequest Request Object
type ShowJobRequest struct {

	// **参数解释**： 任务ID。获取方式：调用创建异步任务（如复制负载均衡器、监听器等）接口后，从响应消息中获取。  **约束限制**： 不涉及  **取值范围**： 不涉及  **默认取值**： 不涉及
	JobId string `json:"job_id"`
}

func (o ShowJobRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowJobRequest struct{}"
	}

	return strings.Join([]string{"ShowJobRequest", string(data)}, " ")
}
