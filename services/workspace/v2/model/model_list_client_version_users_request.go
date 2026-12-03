package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListClientVersionUsersRequest Request Object
type ListClientVersionUsersRequest struct {

	// 客户端版本号。
	ClientVersion string `json:"client_version"`

	// 操作系统类型（Linux/Windows/Android/Mac），代码层校验。
	OsType string `json:"os_type"`

	// 用户名（模糊匹配，不含@domain后缀）。
	UserName *string `json:"user_name,omitempty"`

	// 终端IP（精确匹配）。
	ClientIp *string `json:"client_ip,omitempty"`

	// 终端MAC地址（精确匹配）。
	ClientMac *string `json:"client_mac,omitempty"`

	// 最后连接时间起始（UTC ISO 8601格式，如2026-07-10T03:52:37Z）。
	LastConnectTimeStart *string `json:"last_connect_time_start,omitempty"`

	// 最后连接时间结束（UTC ISO 8601格式，如2026-07-10T03:52:37Z）。
	LastConnectTimeEnd *string `json:"last_connect_time_end,omitempty"`

	// 分页偏移量。
	Offset *int32 `json:"offset,omitempty"`

	// 分页大小。
	Limit *int32 `json:"limit,omitempty"`

	// 时区标识（IANA时区ID，如 Asia/Shanghai；或UTC偏移，如 +08:00）。不传时last_login_time按UTC返回，传入时按指定时区转换。
	Timezone *string `json:"timezone,omitempty"`
}

func (o ListClientVersionUsersRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListClientVersionUsersRequest struct{}"
	}

	return strings.Join([]string{"ListClientVersionUsersRequest", string(data)}, " ")
}
