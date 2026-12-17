package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/sdktime"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// Taint 污点。
type Taint struct {

	// 键。
	Key string `json:"key"`

	// 值。
	Value *string `json:"value,omitempty"`

	// 作用效果。
	Effect string `json:"effect"`

	// **参数解释**：添加污点的时间。
	TimeAdded *sdktime.SdkTime `json:"timeAdded,omitempty"`
}

func (o Taint) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Taint struct{}"
	}

	return strings.Join([]string{"Taint", string(data)}, " ")
}
