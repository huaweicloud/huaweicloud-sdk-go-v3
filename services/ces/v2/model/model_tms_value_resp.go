package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// TmsValueResp **参数解释**： TMS标签值规范。 **取值范围**： 长度为0到255个字符。
type TmsValueResp struct {
}

func (o TmsValueResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "TmsValueResp struct{}"
	}

	return strings.Join([]string{"TmsValueResp", string(data)}, " ")
}
