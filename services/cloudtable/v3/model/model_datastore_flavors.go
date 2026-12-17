package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DatastoreFlavors 某一个引擎版本下的规格与特性信息。
type DatastoreFlavors struct {
	Datastore *ClusterDatastore `json:"datastore"`

	// **参数解释**：该引擎版本支持的 feature_map 键及其取值规则。 **约束限制**：不涉及。 **取值范围**：数组元素个数 0-64。 **默认取值**：不涉及，无特性配置时返回空数组。
	SupportedFeatures []FeatureSpec `json:"supported_features"`

	// **参数解释**：按节点类型分组的规格列表。 **约束限制**：不涉及。 **取值范围**：数组元素个数 0-16。 **默认取值**：不涉及，无匹配规格时返回空数组。
	FlavorGroups []InstanceTypeFlavorGroup `json:"flavor_groups"`
}

func (o DatastoreFlavors) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DatastoreFlavors struct{}"
	}

	return strings.Join([]string{"DatastoreFlavors", string(data)}, " ")
}
