package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CheckKerberosPasswordRsp 检查AD密码正确性和有效期响应。
type CheckKerberosPasswordRsp struct {

	// AD ldap连接账号。
	UserName *string `json:"user_name,omitempty"`

	// 上次修改密码时间。
	PwdLastSetTime *string `json:"pwd_last_set_time,omitempty"`

	// 密码永不过期。
	PwdNeverExpired *bool `json:"pwd_never_expired,omitempty"`

	// 密码有效天数。
	PwdValidDays *int32 `json:"pwd_valid_days,omitempty"`

	// 密码正确性。
	PwdValid *bool `json:"pwd_valid,omitempty"`

	// 账户永不过期。
	AccountNeverExpired *bool `json:"account_never_expired,omitempty"`

	// 账户过期时间。
	AccountExpiredTime *string `json:"account_expired_time,omitempty"`
}

func (o CheckKerberosPasswordRsp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CheckKerberosPasswordRsp struct{}"
	}

	return strings.Join([]string{"CheckKerberosPasswordRsp", string(data)}, " ")
}
