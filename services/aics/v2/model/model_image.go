package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type Image struct {

	// **参数解释** : IMS镜像ID。 **取值范围** : UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	ImageId *string `json:"image_id,omitempty"`

	// **参数解释**: 镜像名称。 **取值范围**: 长度为1-128个字符，支持中文、英文、数字及下划线（_）、中划线（-）、点（.），可包含空格，但首尾不能为空格。
	Name *string `json:"name,omitempty"`

	Arch *ArchEnum `json:"arch,omitempty"`

	// **参数解释**: 镜像状态。 **取值范围**:  - ACTIVE：镜像可用。 - INACTIVE：镜像不可用。
	Status *string `json:"status,omitempty"`

	// **参数解释**: 镜像平台标识。 **取值范围**: 不涉及。
	Platform *string `json:"platform,omitempty"`

	// **参数解释**: 操作系统版本。 **取值范围**: 不涉及。
	OsVersion *string `json:"os_version,omitempty"`

	// **参数解释**: 最小系统盘大小（GB）。 **取值范围**: 不涉及。
	MinDiskSize *int32 `json:"min_disk_size,omitempty"`

	// **参数解释**: 操作系统位数。 **取值范围**: 32bit、64bit。
	OsBit *string `json:"os_bit,omitempty"`
}

func (o Image) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Image struct{}"
	}

	return strings.Join([]string{"Image", string(data)}, " ")
}
