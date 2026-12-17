package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// SelectedUnitResp **参数解释**： 用户在页面中选择的指标单位， 用于后续指标数据回显和计算。字符串最大长度为64。    **取值范围**： 长度为0到64个字符。
type SelectedUnitResp struct {
}

func (o SelectedUnitResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SelectedUnitResp struct{}"
	}

	return strings.Join([]string{"SelectedUnitResp", string(data)}, " ")
}
