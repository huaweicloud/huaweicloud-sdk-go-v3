package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListAssistAuthConfigsResponse Response Object
type ListAssistAuthConfigsResponse struct {

	// 策略列表，按优先级数字由小到大排序
	Configs *[]AssistAuthConfigStrategy `json:"configs,omitempty"`

	// 总数
	Count          *int32 `json:"count,omitempty"`
	HttpStatusCode int    `json:"-"`
}

func (o ListAssistAuthConfigsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListAssistAuthConfigsResponse struct{}"
	}

	return strings.Join([]string{"ListAssistAuthConfigsResponse", string(data)}, " ")
}
