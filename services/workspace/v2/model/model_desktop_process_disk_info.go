package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DesktopProcessDiskInfo 进程磁盘信息。
type DesktopProcessDiskInfo struct {

	// 每秒磁盘读字节数。
	IoReadBytesPerSec *int64 `json:"io_read_bytes_per_sec,omitempty"`

	// 每秒磁盘写字节数。
	IoWriteBytesPerSec *int64 `json:"io_write_bytes_per_sec,omitempty"`
}

func (o DesktopProcessDiskInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DesktopProcessDiskInfo struct{}"
	}

	return strings.Join([]string{"DesktopProcessDiskInfo", string(data)}, " ")
}
