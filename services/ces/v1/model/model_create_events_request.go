package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateEventsRequest Request Object
type CreateEventsRequest struct {

	// **参数解释**： 上报自定义事件列表。 **约束限制**： 包含的指标数据对象个数为1~100。
	Body *[]CreateEventsRequestBody `json:"body,omitempty"`
}

func (o CreateEventsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateEventsRequest struct{}"
	}

	return strings.Join([]string{"CreateEventsRequest", string(data)}, " ")
}
