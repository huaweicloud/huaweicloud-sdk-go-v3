package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RollupDimension **参数解释**： 聚合维度。 **约束限制**： 当rollup_enable为true时必填。 **取值范围**： 长度为1到32个字符，可以聚合到指标所属维度及指标所属维度的上层维度，当指标所在维度是一维时，可以聚合到用户维度。 **默认取值**： 不涉及。
type RollupDimension struct {
}

func (o RollupDimension) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RollupDimension struct{}"
	}

	return strings.Join([]string{"RollupDimension", string(data)}, " ")
}
