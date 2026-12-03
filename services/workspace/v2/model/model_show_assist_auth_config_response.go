package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowAssistAuthConfigResponse Response Object
type ShowAssistAuthConfigResponse struct {
	OtpConfigInfo *OtpConfigInfo `json:"otp_config_info,omitempty"`

	// 主认证配置id
	MainAuthConfigId *string `json:"main_auth_config_id,omitempty"`

	// 策略ID
	ConfigId *string `json:"config_id,omitempty"`

	// 策略名称
	Name *string `json:"name,omitempty"`

	// 优先级
	Priority *int32 `json:"priority,omitempty"`

	// 认证类型。 - NONE：无辅助认证 - OTP：OTP辅助认证 - RADIUS_GATEWAY：一步法RADIUS辅助认证 - RADIUS：RADIUS辅助认证 - SMS_MFA：短信MFA辅助认证
	AuthType *string `json:"auth_type,omitempty"`

	// 接入模式 - INTERNET：互联网接入 - DEDICATED：专线接入 - BOTH: 全部
	AccessMode *string `json:"access_mode,omitempty"`

	// 策略描述
	Description *string `json:"description,omitempty"`

	// 是否启用
	Enabled        *bool `json:"enabled,omitempty"`
	HttpStatusCode int   `json:"-"`
}

func (o ShowAssistAuthConfigResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowAssistAuthConfigResponse struct{}"
	}

	return strings.Join([]string{"ShowAssistAuthConfigResponse", string(data)}, " ")
}
