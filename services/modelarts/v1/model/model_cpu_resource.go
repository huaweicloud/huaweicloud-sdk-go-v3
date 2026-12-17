package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type CpuResource struct {

	// **参数解释：** CPU 核数。 **取值范围：** 不涉及。
	Quantity *float64 `json:"quantity,omitempty"`
}

func (o CpuResource) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CpuResource struct{}"
	}

	return strings.Join([]string{"CpuResource", string(data)}, " ")
}
