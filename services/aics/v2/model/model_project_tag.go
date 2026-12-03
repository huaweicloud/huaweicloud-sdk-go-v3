package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ProjectTag 项目内某一标签键及其全部取值的聚合结果。
type ProjectTag struct {

	// **参数解释**: 标签键。 **取值范围**: 最大 128 个 Unicode 字符。
	Key *string `json:"key,omitempty"`

	// **参数解释**: 该标签键在项目内出现过的全部取值（已去重）。 **取值范围**: 不涉及。
	Values *[]string `json:"values,omitempty"`
}

func (o ProjectTag) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ProjectTag struct{}"
	}

	return strings.Join([]string{"ProjectTag", string(data)}, " ")
}
