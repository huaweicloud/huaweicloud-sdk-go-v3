package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ResourceGroupIdResp **参数解释**： 资源分组ID。 **取值范围**： 以rg开头，后跟0到22位由字母或数字组成的字符串。总长度为2到24个字符。
type ResourceGroupIdResp struct {
}

func (o ResourceGroupIdResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ResourceGroupIdResp struct{}"
	}

	return strings.Join([]string{"ResourceGroupIdResp", string(data)}, " ")
}
