package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// NodeSecurityGroup **参数解释**: 安全组ID。 **约束限制**: 不涉及。 **取值范围**: UUID格式。可通过VPC安全组控制台获取。 **默认取值**: 不涉及。
type NodeSecurityGroup struct {
}

func (o NodeSecurityGroup) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NodeSecurityGroup struct{}"
	}

	return strings.Join([]string{"NodeSecurityGroup", string(data)}, " ")
}
