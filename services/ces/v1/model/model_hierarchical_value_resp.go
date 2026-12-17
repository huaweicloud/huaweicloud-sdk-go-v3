package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// HierarchicalValueResp **参数解释**： 多层级告警阈值。 **取值范围**： 长度为0到256的JSON格式字符串。
type HierarchicalValueResp struct {
}

func (o HierarchicalValueResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "HierarchicalValueResp struct{}"
	}

	return strings.Join([]string{"HierarchicalValueResp", string(data)}, " ")
}
