package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ComparisonOperatorResp **参数解释**： 阈值符号。     **取值范围**： - \\> 大于 - < 小于 - \\>= 大于等于 - <= 小于等于 - = 等于 - != 不等于 - cycle_decrease 环比下降 - cycle_increase 环比上升 - cycle_wave 环比波动
type ComparisonOperatorResp struct {
}

func (o ComparisonOperatorResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ComparisonOperatorResp struct{}"
	}

	return strings.Join([]string{"ComparisonOperatorResp", string(data)}, " ")
}
