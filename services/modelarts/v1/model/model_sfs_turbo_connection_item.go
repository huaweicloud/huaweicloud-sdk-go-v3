package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// SfsTurboConnectionItem 通过挂载网卡方式打通网络参数模型。
type SfsTurboConnectionItem struct {

	// **参数解释**：sfsTurbo实例的名称。 **取值范围**：不涉及。
	Name string `json:"name"`

	// **参数解释**：sfsTurbo实例的ID。 **取值范围**：不涉及。
	SfsId string `json:"sfsId"`
}

func (o SfsTurboConnectionItem) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SfsTurboConnectionItem struct{}"
	}

	return strings.Join([]string{"SfsTurboConnectionItem", string(data)}, " ")
}
