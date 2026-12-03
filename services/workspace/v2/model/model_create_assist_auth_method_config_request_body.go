package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateAssistAuthMethodConfigRequestBody 创建辅助认证策略配置请求
type CreateAssistAuthMethodConfigRequestBody struct {

	// 策略名称，仅支持中英文字符、数字、- 和 _
	Name *string `json:"name,omitempty"`

	// 优先级，范围 1-100
	Priority *int32 `json:"priority,omitempty"`

	// 认证类型。 - NONE：无辅助认证 - OTP：OTP辅助认证 - RADIUS_GATEWAY：一步法RADIUS辅助认证 - RADIUS：RADIUS辅助认证 - SMS_MFA：短信MFA辅助认证
	AuthType *string `json:"auth_type,omitempty"`

	// 接入模式 - INTERNET：互联网接入 - DEDICATED：专线接入 - BOTH: 全部
	AccessMode *string `json:"access_mode,omitempty"`

	// 要应用的用户/用户组列表。
	ApplyObjects *[]ApplyObjectsForStrategy `json:"apply_objects,omitempty"`

	// 策略描述
	Description *string `json:"description,omitempty"`

	// 是否启用
	Enabled *bool `json:"enabled,omitempty"`
}

func (o CreateAssistAuthMethodConfigRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateAssistAuthMethodConfigRequestBody struct{}"
	}

	return strings.Join([]string{"CreateAssistAuthMethodConfigRequestBody", string(data)}, " ")
}
