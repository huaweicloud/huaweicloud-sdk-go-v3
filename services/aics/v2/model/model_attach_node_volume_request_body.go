package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// AttachNodeVolumeRequestBody **参数解释** : 绑定磁盘请求体。 **约束限制** : 不涉及。 **取值范围** : 不涉及。 **默认取值** : 不涉及。
type AttachNodeVolumeRequestBody struct {

	// **参数解释** : 磁盘ID。 **约束限制** : 不涉及。 **取值范围** : UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值** : 不涉及。
	VolumeId string `json:"volume_id"`

	// **参数解释** : 是否随实例释放。 **约束限制** : 不涉及。 **取值范围** :  - true - false  **默认取值** : false。
	DeleteOnTermination *bool `json:"delete_on_termination,omitempty"`
}

func (o AttachNodeVolumeRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AttachNodeVolumeRequestBody struct{}"
	}

	return strings.Join([]string{"AttachNodeVolumeRequestBody", string(data)}, " ")
}
