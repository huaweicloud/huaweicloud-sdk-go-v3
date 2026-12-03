package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// Volume **参数解释** : 节点服务器磁盘信息。 **取值范围** : 不涉及。
type Volume struct {

	// **参数解释** : EVS盘大小，单位GB。 **取值范围** : 1~32768。
	Size *int32 `json:"size,omitempty"`

	// **参数解释** : 是否系统盘。 **取值范围** :  - true - false
	IsRoot *bool `json:"is_root,omitempty"`

	// **参数解释** : 磁盘是否为创建时强绑定的磁盘，强绑定的磁盘不允许卸载。 **取值范围** :  - true：强绑定的磁盘，不允许卸载 - false：非强绑定的磁盘，允许卸载
	IsBind *bool `json:"is_bind,omitempty"`

	// **参数解释** : EVS盘类型。 **取值范围** : 不涉及。
	VolumeType *string `json:"volume_type,omitempty"`

	// **参数解释** : EVS盘的ID。 **取值范围** : UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	VolumeId *string `json:"volume_id,omitempty"`
}

func (o Volume) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Volume struct{}"
	}

	return strings.Join([]string{"Volume", string(data)}, " ")
}
