package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DesktopProcessInfo 桌面实时进程信息。
type DesktopProcessInfo struct {

	// 进程ID。
	Pid *int64 `json:"pid,omitempty"`

	// 进程名称。
	Name *string `json:"name,omitempty"`

	// 进程状态。running 运行中，stopped 已停止。
	Status *string `json:"status,omitempty"`

	// 进程命令行。
	Commandline *string `json:"commandline,omitempty"`

	// 会话ID。
	SessionId *int32 `json:"session_id,omitempty"`

	// CPU占用率。
	CpuPercent *float64 `json:"cpu_percent,omitempty"`

	// 进程架构。
	Arch *string `json:"arch,omitempty"`

	// 进程组ID。
	GroupId *int32 `json:"group_id,omitempty"`

	// 进程组名称。
	GroupName *string `json:"group_name,omitempty"`

	// 是否为云桌面关键进程，1表示是，0表示否。
	HuaweiCloudProcess *int32 `json:"huawei_cloud_process,omitempty"`

	Memory *DesktopProcessMemoryInfo `json:"memory,omitempty"`

	Disk *DesktopProcessDiskInfo `json:"disk,omitempty"`

	Network *DesktopProcessNetworkInfo `json:"network,omitempty"`

	Gpu *DesktopProcessGpuInfo `json:"gpu,omitempty"`

	// 线程数。
	ThreadCount *int32 `json:"thread_count,omitempty"`

	// 句柄数。
	HandleCount *int32 `json:"handle_count,omitempty"`

	// 进程所属用户。
	User *string `json:"user,omitempty"`

	// 进程启动时间，Unix时间戳，单位秒。
	StartTime *int64 `json:"start_time,omitempty"`
}

func (o DesktopProcessInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DesktopProcessInfo struct{}"
	}

	return strings.Join([]string{"DesktopProcessInfo", string(data)}, " ")
}
