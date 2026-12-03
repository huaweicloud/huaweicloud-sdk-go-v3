package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// FailedDesktop 校验失败的桌面信息。
type FailedDesktop struct {

	// 桌面ID。
	DesktopId *string `json:"desktop_id,omitempty"`

	// 桌面名称。
	DesktopName *string `json:"desktop_name,omitempty"`

	// 错误码。
	ErrorCode *string `json:"error_code,omitempty"`

	// 错误描述。
	ErrorMsg *string `json:"error_msg,omitempty"`
}

func (o FailedDesktop) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "FailedDesktop struct{}"
	}

	return strings.Join([]string{"FailedDesktop", string(data)}, " ")
}
