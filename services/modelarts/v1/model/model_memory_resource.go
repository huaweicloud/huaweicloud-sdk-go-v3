package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type MemoryResource struct {

	// **参数解释：** 内存数量。 **取值范围：** 不涉及。
	Quantity *float64 `json:"quantity,omitempty"`

	// **参数解释：** 内存单位。 **取值范围：** 不涉及。
	Unit *string `json:"unit,omitempty"`
}

func (o MemoryResource) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "MemoryResource struct{}"
	}

	return strings.Join([]string{"MemoryResource", string(data)}, " ")
}
