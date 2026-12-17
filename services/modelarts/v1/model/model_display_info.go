package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DisplayInfo 步长选项对外展示的名称。
type DisplayInfo struct {

	// **参数解释**：中文名称。 **取值范围**：不涉及。
	ZhCN *string `json:"zh_CN,omitempty"`

	// **参数解释**：英文名称。 **取值范围**：不涉及。
	EnUS *string `json:"en_US,omitempty"`
}

func (o DisplayInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DisplayInfo struct{}"
	}

	return strings.Join([]string{"DisplayInfo", string(data)}, " ")
}
