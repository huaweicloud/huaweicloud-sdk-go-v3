package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowOsConfigResponse Response Object
type ShowOsConfigResponse struct {

	// **参数解释**：网络配置项。
	NetworkCidrs *[]string `json:"networkCidrs,omitempty"`

	// **参数解释**：用户可创建网络个数配额。 **取值范围**：不涉及
	NetworkQuota *int32 `json:"networkQuota,omitempty"`

	// **参数解释**：可选的网络子网类型列表。
	NetworkSubnetTypes *[]string `json:"networkSubnetTypes,omitempty"`

	// **参数解释**：用户可创建资源池个数配额。 **取值范围**：不涉及
	PoolQuota *int32 `json:"poolQuota,omitempty"`

	// **参数解释**：当前环境/局点是否支持创建高可用资源池。 **取值范围**： - true：支持 - false：不支持
	PoolHighAvailable *bool `json:"poolHighAvailable,omitempty"`

	// **参数解释**：资源池支持包含的最多的资源规格数量。 **取值范围**：不涉及。
	MaxPoolFlavors *int32 `json:"maxPoolFlavors,omitempty"`

	// **参数解释**：k8s集群管理节点规格列表。 **取值范围**：不涉及。
	ClusterFlavorSpecs *string `json:"clusterFlavorSpecs,omitempty"`

	// **参数解释**：当前环境导入的license支持创建的作业类型。 **取值范围**：可选值如下：   - single：标识只支持创建单训练、单推理的资源池   - multi：表示支持创建训推共池。
	LicenseScopeType *string `json:"licenseScopeType,omitempty"`

	// **参数解释**：支持选择的节点镜像版本列表。
	NodeOSVersionSupport *[]OsVersion `json:"nodeOSVersionSupport,omitempty"`

	// **参数解释**：支持的磁盘类型。
	VolumeTypes *[]string `json:"volumeTypes,omitempty"`

	// **参数解释**：资源池作业类型相关配置信息。
	PoolScopePlugins *[]PoolScopePlugin `json:"poolScopePlugins,omitempty"`

	// 参数解释：创建lite cluster支持选择的cce集群版本列表。 取值范围：不涉及。
	LiteClusterSupportCceVersions *[]string `json:"liteClusterSupportCceVersions,omitempty"`

	AutoRecoveryDefaults *IdleAutoRecoveryDefaults `json:"autoRecoveryDefaults,omitempty"`
	HttpStatusCode       int                       `json:"-"`
}

func (o ShowOsConfigResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowOsConfigResponse struct{}"
	}

	return strings.Join([]string{"ShowOsConfigResponse", string(data)}, " ")
}
