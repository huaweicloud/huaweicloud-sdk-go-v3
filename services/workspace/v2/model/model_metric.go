package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// Metric 指标。
type Metric struct {

	// 指标名称。
	MetricName *string `json:"metric_name,omitempty"`

	// 指标值。
	MetricValue *float64 `json:"metric_value,omitempty"`

	// 字符串型指标值，不同指标格式如下： cpu_top: [{\"rk\": 1, \"p\":1234, \"n\":\"chrome.exe\",\"c\":18.5}] rk：排名，p：进程ID，n：进程名称，c：CPU使用率（%）。 mem_top: [{\"rk\": 1, \"p\":1234, \"n\":\"chrome.exe\",\"m\":2048}] rk：排名，p：进程ID，n：进程名称，m：内存使用量（MB）。 disk_activity_top: [{\"rk\": 1, \"p\":1234, \"n\":\"chrome.exe\",\"r\":10485730, \"w\": 2097152}] rk：排名，p：进程ID，n：进程名称，r：读取速度（Kbps），w：写入速度（Kbps）。 disk_read_top: 同 disk_activity_top 格式。 disk_write_top: 同 disk_activity_top 格式。 net_in_top: [{\"rk\": 1, \"p\":1234, \"n\":\"chrome.exe\",\"r\":85730, \"s\":7152}] rk：排名，p：进程ID，n：进程名称，r：接收速度（Kbps），s：发送速度（Kbps）。 net_out_top: 同 net_in_top 格式。 handle_top: [{\"rk\": 1, \"p\":1234, \"n\":\"chrome.exe\",\"h\":85730}] rk：排名，p：进程ID，n：进程名称，h：句柄数（个）。 gpu_mem_top: [{\"rk\": 1, \"p\":1234, \"n\":\"chrome.exe\",\"g\":85730}] rk：排名，p：进程ID，n：进程名称，g：显存使用量（MB）。 inventory_apps: [{\"n\": \"VLC media player\", \"v\": \"3.0.8\", \"p\": \"VideoLan\", \"t\": \"2025-04-18\"}] n：应用名称，v：版本，p：发布者，t：安装时间。 inventory_services: [{\"n\": \"AJRouter\", \"d\": \"AIJoyn Router Service\", \"s\": \"Stopped\", \"st\": \"Manual\"}] n：服务名称，d：描述，s：状态（Running 运行中，Stopped 已停止，Paused 暂停），st：启动类型（Automatic 自动启动，Manual 手动启动，Disabled 禁止，Unknown 未知）。 inventory_drivers: [{\"n\": \"1394ohci\", \"d\": \"1394 OHCI Compliant Host Controller\", \"s\": \"Stopped\"}] n：驱动名称，d：描述，s：状态（Running 运行中，Stopped 已停止，Paused 暂停）。 inventory_devices: [{\"n\": \"Token 3000\", \"vid\": \"xxxx\", \"pid\": \"yyyy\", \"dr\": \"zzz.inf\"}] n：设备名称，vid：供应商编号，pid：产品编号，dr：驱动。
	StringValue *string `json:"string_value,omitempty"`
}

func (o Metric) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Metric struct{}"
	}

	return strings.Join([]string{"Metric", string(data)}, " ")
}
