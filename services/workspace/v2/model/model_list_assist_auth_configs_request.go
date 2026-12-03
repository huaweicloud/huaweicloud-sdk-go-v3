package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListAssistAuthConfigsRequest Request Object
type ListAssistAuthConfigsRequest struct {

	// 策略ID。
	ConfigId *string `json:"config_id,omitempty"`

	// 策略名称。
	Name *string `json:"name,omitempty"`

	// 认证类型。
	AuthType *string `json:"auth_type,omitempty"`

	// 是否启用。
	Enabled *bool `json:"enabled,omitempty"`

	// 接入模式： - INTERNET：互联网接入。 - DEDICATED：专线接入。 - BOTH: 全部。
	AccessMode *string `json:"access_mode,omitempty"`

	// 优先级。
	Priority *int32 `json:"priority,omitempty"`

	// 模糊查询关键词。
	Keyword *string `json:"keyword,omitempty"`

	// 用于分页查询，查询的起始记录序号，从0开始。
	Offset *int32 `json:"offset,omitempty"`

	// 用于分页查询，返回查询应用对象限制。取值范围1-100，默认值是20。
	Limit *int32 `json:"limit,omitempty"`
}

func (o ListAssistAuthConfigsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListAssistAuthConfigsRequest struct{}"
	}

	return strings.Join([]string{"ListAssistAuthConfigsRequest", string(data)}, " ")
}
