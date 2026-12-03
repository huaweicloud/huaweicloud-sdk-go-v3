package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// LocalDiskInfo 超节点规格&节点规格的本地磁盘规格信息
type LocalDiskInfo struct {

	// **参数解释**: 本地盘类型，用于标识本地盘的存储介质类型，影响磁盘的IO性能。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	Type string `json:"type"`

	// **参数解释**: 同类型本地盘的数量。该参数用于描述超节点规格&节点规格中同类型本地盘的配置数量，影响节点的本地存储能力。 **取值范围**: 最小1，最大64。
	Count int32 `json:"count"`

	// **参数解释**: 单块本地盘的容量大小，单位为GiB。该参数用于描述单块本地盘的存储容量，影响节点的本地存储空间。 **取值范围**: 最小1，最大99999，以实际设备参数为准。
	SizeGb int32 `json:"size_gb"`
}

func (o LocalDiskInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "LocalDiskInfo struct{}"
	}

	return strings.Join([]string{"LocalDiskInfo", string(data)}, " ")
}
