package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// TmsKeyResp **参数解释**： TMS标签键规范 **取值范围**： 长度为1到128个字符。
type TmsKeyResp struct {
}

func (o TmsKeyResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "TmsKeyResp struct{}"
	}

	return strings.Join([]string{"TmsKeyResp", string(data)}, " ")
}
