package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// AdvancedConfigResponse 部署高级配置。
type AdvancedConfigResponse struct {

	// **参数解释：** 部署超时时间。
	DeployTimeoutMinutes *int32 `json:"deploy_timeout_minutes,omitempty"`

	UpgradeConfig *UpgradeConfigResponse `json:"upgrade_config,omitempty"`

	ServiceSecret *ServiceSecretResponse `json:"service_secret,omitempty"`

	// **参数解释：** 智能路由开关。 **取值范围：** - TRUE：开启智能路由。 - FALSE：不开启智能路由。
	DynamicRoutingEnable *bool `json:"dynamic_routing_enable,omitempty"`

	// **参数解释：** 智能路由策略。 **取值范围：** - ROUND_ROBIN：轮询。 - ORIGIN_IP_HASH：源IP哈希。 - MIN_CONN：最小连接数。 - MIN_FIRST_TOKEN_TIME：最小首token时延。 - COMPOSITE：综合负载。 - SLO_BASED：SLO优先级。
	Strategy *string `json:"strategy,omitempty"`

	// **参数解释：** 指标接口服务请求协议。 **取值范围：** - HTTP：HTTP协议。 - HTTPS：HTTPS协议。
	MetricApiScheme *string `json:"metric_api_scheme,omitempty"`

	// **参数解释：** 指标接口端口号。 **取值范围：** [1, 65535]。
	MetricApiPort *string `json:"metric_api_port,omitempty"`

	// **参数解释：** 指标接口path。 **取值范围：** 默认值metrics。
	MetricApiPath *string `json:"metric_api_path,omitempty"`

	// **参数解释：** 是否开启EMS加速。 **取值范围：** - TRUE：开启EMS加速。 - FALSE：不开启EMS加速。
	EmsEnable *bool `json:"ems_enable,omitempty"`

	// **参数解释：** 自定义监控采集指标地址。
	CustomMetricsPath *string `json:"custom_metrics_path,omitempty"`

	// **参数解释：** Mooncake缓存开关。 **约束限制：** 不涉及。 **取值范围：** - true：开启Mooncake缓存开关。 - false：关闭Mooncake缓存开关。 **默认取值：** false
	MooncakeEnable *bool `json:"mooncake_enable,omitempty"`

	// **参数解释：** 容器端口号。 **取值范围：** [1, 65535]。
	Port *int32 `json:"port,omitempty"`

	// **参数解释：** 服务请求协议。当选择WSS与WS时，服务接口会升级为WebSocket。开启WebSocket时，不支持同时设置“服务流量限制”。 **取值范围：** - HTTP：HTTP协议。 - HTTPS：HTTPS协议。 - WSS：WebSocket Secure协议。 - WS：WebSocket协议。 - [TCP：传输控制协议。](tag:hws,hws_hk) - [NA：不使用任何协议。](tag:hws,hws_hk)
	Protocol *string `json:"protocol,omitempty"`

	// **参数解释：** 网络隔离开关。开启后，部署实例之间的网络流量将被隔离，提升安全性。 **约束限制：** - 专属资源池：可传 true 或 false，不传时默认 true。 - 公共资源池：强制 true，传入 false 将返回 400 错误。 **取值范围：** - true：开启网络隔离。 - false：关闭网络隔离。 **默认取值：** true
	NetworkIsolationEnable *bool `json:"network_isolation_enable,omitempty"`

	// **参数解释：** 额外端口列表。除主端口（port 字段）外的其他监听端口。 **约束限制：** - 专属资源池：最多配置 10 个额外端口，端口号不能与主端口重复。 - 公共资源池：不支持额外端口，传入非空值将返回 400 错误。 **默认取值：** 不涉及（为空表示无额外端口）。
	Ports *[]PortConfig `json:"ports,omitempty"`

	InternalAccess *InternalAccess `json:"internal_access,omitempty"`
}

func (o AdvancedConfigResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AdvancedConfigResponse struct{}"
	}

	return strings.Join([]string{"AdvancedConfigResponse", string(data)}, " ")
}
