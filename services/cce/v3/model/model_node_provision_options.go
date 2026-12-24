package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type NodeProvisionOptions struct {

	// **参数解释**： 多规格实例分配策略。当配置了多个规格时，弹性伸缩（AS）服务根据该策略选择实际创建的实例规格。 **约束限制**： 不涉及 **取值范围**： - capacity-optimized-prioritized：在规格容量满足范围内按用户指定的规格列表顺序排序，适用于竞价计费模式。 - price-capacity-optimized：按规格容量+价格数据排序，适用于竞价计费模式。 - capacity-optimized：按规格容量排序，适用于竞价计费模式。 - lowest-price：按规格价格排序，适用于竞价/按需计费模式。 - prioritized：按用户指定的规格列表顺序排序，适用于按需计费模式。  **默认取值**： 竞价计费时默认为lowest-price；按需计费时默认为prioritized。
	AllocationStrategy *string `json:"allocationStrategy,omitempty"`

	// **参数解释**： 待创建节点可用的可用区列表，弹性伸缩（AS）服务将从该列表中为每个实例选择合适的可用区。 **约束限制**： - 至少需要指定1个可用区 - 当集群为分布式集群时，所选可用区必须归属于当前分区（partition）。  **取值范围**： [CCE支持的可用区请参考[地区和终端节点](https://console.huaweicloud.com/apiexplorer/#/endpoint/CCE)。](tag:hws) [CCE支持的可用区请参考[地区和终端节点](https://console-intl.huaweicloud.com/apiexplorer/#/endpoint/CCE)。](tag:hws_hk) **默认取值**： 不涉及
	AvailableZones []string `json:"availableZones"`

	// **参数解释**： 待创建节点可用的规格列表，弹性伸缩（AS）服务将从该列表中为每个实例选择合适的规格。 **约束限制**： - 数量为1~10。 - 不支持按需计费规格和竞价计费规格混用 - 不支持x86和ARM规格混用 - 不支持裸金属服务器 BMS 规格  **取值范围**： 不涉及 **默认取值**： 不涉及
	Flavors []string `json:"flavors"`
}

func (o NodeProvisionOptions) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NodeProvisionOptions struct{}"
	}

	return strings.Join([]string{"NodeProvisionOptions", string(data)}, " ")
}
