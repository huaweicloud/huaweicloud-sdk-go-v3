package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ReinstallServerConfig 节点重装场景服务器配置
type ReinstallServerConfig struct {

	// **参数解释**： 云服务器标签（资源标签），键必须唯一，CCE支持的最大用户自定义标签数量依region而定，自定义标签数上限为8个。 **约束限制**： 不涉及
	UserTags *[]UserTag `json:"userTags,omitempty"`

	// **参数解释**： 是否开启云监控（CES）。开启后，节点安装完成时将自动安装 CES Agent，用户可在 CES 控制台查看主机监控指标和告警。  **约束限制**： - 该配置仅在镜像已内置 UniAgent 时生效。部分公共镜像已内置，[例如 Huawei Cloud EulerOS 2.0、Ubuntu 22.04 等，](tag:hws,hws_hk)私有镜像需用户自行内置。 - 对于自定义节点池，重置或纳管节点时该参数不生效，节点将自动继承节点池配置中的对应设置。  **取值范围**： - true：开启 CES 监控 - false：关闭 CES 监控  **默认取值**： false
	EnabledCESMonitoring *bool `json:"enabledCESMonitoring,omitempty"`

	RootVolume *ReinstallVolumeSpec `json:"rootVolume,omitempty"`
}

func (o ReinstallServerConfig) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ReinstallServerConfig struct{}"
	}

	return strings.Join([]string{"ReinstallServerConfig", string(data)}, " ")
}
