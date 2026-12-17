package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type ResourceQuantity struct {

	// **参数解释：** 资源数量。 **取值范围：** 不涉及。
	Quantity *float64 `json:"quantity,omitempty"`

	// **参数解释：** 资源类型。 **取值范围：** 不涉及。
	Type *string `json:"type,omitempty"`
}

func (o ResourceQuantity) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ResourceQuantity struct{}"
	}

	return strings.Join([]string{"ResourceQuantity", string(data)}, " ")
}
