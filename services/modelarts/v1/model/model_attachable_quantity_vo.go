package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// AttachableQuantityVo **参数解释**：规格可挂载配置信息，如可挂载网卡数量。 **取值范围**：不涉及。
type AttachableQuantityVo struct {

	// **参数解释**：支持可挂载网卡数量。 **取值范围**：不涉及。
	Ports *int32 `json:"ports,omitempty"`
}

func (o AttachableQuantityVo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AttachableQuantityVo struct{}"
	}

	return strings.Join([]string{"AttachableQuantityVo", string(data)}, " ")
}
