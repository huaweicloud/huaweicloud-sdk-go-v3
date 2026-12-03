package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DesktopProcessNetworkInfo 进程网络信息。
type DesktopProcessNetworkInfo struct {

	// 每秒网络发送字节数。
	SendBytesPerSec *int64 `json:"send_bytes_per_sec,omitempty"`

	// 每秒网络接收字节数。
	RecvBytesPerSec *int64 `json:"recv_bytes_per_sec,omitempty"`
}

func (o DesktopProcessNetworkInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DesktopProcessNetworkInfo struct{}"
	}

	return strings.Join([]string{"DesktopProcessNetworkInfo", string(data)}, " ")
}
