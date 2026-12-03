package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// HypernodeSecurityGroup **参数解释**: 安全组ID。 **约束限制**: 不涉及。 **取值范围**: UUID格式。可通过VPC安全组控制台获取。 **默认取值**: 不涉及。
type HypernodeSecurityGroup struct {
}

func (o HypernodeSecurityGroup) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "HypernodeSecurityGroup struct{}"
	}

	return strings.Join([]string{"HypernodeSecurityGroup", string(data)}, " ")
}
