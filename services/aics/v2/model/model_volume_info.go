package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// VolumeInfo 云硬盘规格信息
type VolumeInfo struct {

	// **参数解释**: 最大支持挂载的云硬盘数量。该参数用于限制可挂载的云硬盘上限，影响存储扩展能力。 **取值范围**: 最小1，最大1024，不允许为0或负数。
	MaxVolumeCount int32 `json:"max_volume_count"`

	// **参数解释**: 支持的磁盘类型列表。 **取值范围**: SSD、ESSD、GPSSD、SAS、SATA等。
	SupportVolumeTypes *[]string `json:"support_volume_types,omitempty"`
}

func (o VolumeInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "VolumeInfo struct{}"
	}

	return strings.Join([]string{"VolumeInfo", string(data)}, " ")
}
