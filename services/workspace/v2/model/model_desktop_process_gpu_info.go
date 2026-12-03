package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DesktopProcessGpuInfo 进程GPU信息。
type DesktopProcessGpuInfo struct {

	// GPU占用率。
	UtilizationPercent *float64 `json:"utilization_percent,omitempty"`

	// GPU显存使用量，单位字节。
	MemoryBytes *int64 `json:"memory_bytes,omitempty"`
}

func (o DesktopProcessGpuInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DesktopProcessGpuInfo struct{}"
	}

	return strings.Join([]string{"DesktopProcessGpuInfo", string(data)}, " ")
}
