package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// MultiMetricName **参数解释**： 多个指标名称。 **约束限制**： 当view为table时，才能传该参数。 **取值范围**： 长度为1到1080个字符，只能选择同维度下多个指标，多个指标名称之间用逗号隔开。 **默认取值**： 不涉及。
type MultiMetricName struct {
}

func (o MultiMetricName) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "MultiMetricName struct{}"
	}

	return strings.Join([]string{"MultiMetricName", string(data)}, " ")
}
