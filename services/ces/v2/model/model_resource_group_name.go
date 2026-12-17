package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ResourceGroupName **参数解释**： 资源分组的名称。  **约束限制**： 不涉及 **取值范围**： 只能为字母、数字、汉字、-或_，长度为1到128个字符。 **默认取值**： 不涉及
type ResourceGroupName struct {
}

func (o ResourceGroupName) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ResourceGroupName struct{}"
	}

	return strings.Join([]string{"ResourceGroupName", string(data)}, " ")
}
