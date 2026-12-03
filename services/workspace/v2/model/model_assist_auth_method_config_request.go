package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// AssistAuthMethodConfigRequest 辅助认证策略请求。
type AssistAuthMethodConfigRequest struct {
	AuthType *AuthAssistEnum `json:"auth_type,omitempty"`

	OtpConfigInfo *OtpConfigInfo `json:"otp_config_info,omitempty"`

	// 策略ID
	ConfigId *string `json:"config_id,omitempty"`

	// 策略名称，仅支持中英文字符、数字、- 和 _
	Name *string `json:"name,omitempty"`

	// 优先级，范围 1-100
	Priority *int32 `json:"priority,omitempty"`

	// 接入模式 - INTERNET：互联网接入 - DEDICATED：专线接入 - BOTH: 全部
	AccessMode *string `json:"access_mode,omitempty"`

	// 策略描述
	Description *string `json:"description,omitempty"`

	// 是否启用
	Enabled *bool `json:"enabled,omitempty"`
}

func (o AssistAuthMethodConfigRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AssistAuthMethodConfigRequest struct{}"
	}

	return strings.Join([]string{"AssistAuthMethodConfigRequest", string(data)}, " ")
}
