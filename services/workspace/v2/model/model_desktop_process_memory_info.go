package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DesktopProcessMemoryInfo 进程内存信息。
type DesktopProcessMemoryInfo struct {

	// 工作集内存大小，单位字节。
	WorkingSetBytes *int64 `json:"working_set_bytes,omitempty"`
}

func (o DesktopProcessMemoryInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DesktopProcessMemoryInfo struct{}"
	}

	return strings.Join([]string{"DesktopProcessMemoryInfo", string(data)}, " ")
}
