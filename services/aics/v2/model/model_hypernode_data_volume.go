package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type HypernodeDataVolume struct {

	// **参数解释**: 数据盘大小，单位GiB。 **约束限制**: 不涉及。 **取值范围**: 10-32768。 **默认取值**: 不涉及。
	Size int32 `json:"size"`

	// **参数解释**: 数据盘类型。 **约束限制**: 支持的磁盘类型列表。 **取值范围**: SSD、ESSD、GPSSD、SAS、SATA等。 **默认取值**: 不涉及。
	Type string `json:"type"`

	// **参数解释**: 数据盘数量。 **约束限制**: 不涉及。 **取值范围**: 1-8。 **默认取值**: 1。
	Count *int32 `json:"count,omitempty"`
}

func (o HypernodeDataVolume) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "HypernodeDataVolume struct{}"
	}

	return strings.Join([]string{"HypernodeDataVolume", string(data)}, " ")
}
