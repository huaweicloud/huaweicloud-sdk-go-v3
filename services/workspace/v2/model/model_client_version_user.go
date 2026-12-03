package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ClientVersionUser 客户端版本用户信息。
type ClientVersionUser struct {

	// 用户名。
	UserName *string `json:"user_name,omitempty"`

	// 客户端版本号。
	ClientVersion *string `json:"client_version,omitempty"`

	// 用户域名（@后面的部分）。
	Domain *string `json:"domain,omitempty"`

	// 操作系统类型（Linux/Windows/Android/Mac）。
	OsType *string `json:"os_type,omitempty"`

	// 终端IP。
	ClientIp *string `json:"client_ip,omitempty"`

	// 终端MAC地址。
	ClientMac *string `json:"client_mac,omitempty"`

	// 最近登录时间（UTC ISO 8601格式）。
	LastLoginTime *string `json:"last_login_time,omitempty"`
}

func (o ClientVersionUser) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ClientVersionUser struct{}"
	}

	return strings.Join([]string{"ClientVersionUser", string(data)}, " ")
}
