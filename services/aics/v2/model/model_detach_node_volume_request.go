package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DetachNodeVolumeRequest Request Object
type DetachNodeVolumeRequest struct {

	// **参数解释** : 节点ID。 **约束限制** : 不涉及。 **取值范围** : UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值** : 不涉及。
	NodeId string `json:"node_id"`

	// **参数解释** : 磁盘ID。 **约束限制** : 不涉及。 **取值范围** : UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值** : 不涉及。
	VolumeId string `json:"volume_id"`
}

func (o DetachNodeVolumeRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DetachNodeVolumeRequest struct{}"
	}

	return strings.Join([]string{"DetachNodeVolumeRequest", string(data)}, " ")
}
