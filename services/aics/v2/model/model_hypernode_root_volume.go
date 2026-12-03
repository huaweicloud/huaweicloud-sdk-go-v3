package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type HypernodeRootVolume struct {

	// **参数解释**: 系统盘大小，单位GiB。 **约束限制**: 不涉及。 **取值范围**: 1-1024。 **默认取值**: 不涉及。
	Size int32 `json:"size"`

	// **参数解释**: 系统盘类型。 **约束限制**: 支持的磁盘类型列表。 **取值范围**: SSD、ESSD、GPSSD、SAS、SATA等。 **默认取值**: 不涉及。
	Type string `json:"type"`
}

func (o HypernodeRootVolume) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "HypernodeRootVolume struct{}"
	}

	return strings.Join([]string{"HypernodeRootVolume", string(data)}, " ")
}
