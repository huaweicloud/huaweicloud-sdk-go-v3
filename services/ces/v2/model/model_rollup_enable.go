package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// RollupEnable **参数解释**： 是否开启聚合。 **约束限制**： 当filter_type为all_instances或resource_groups时，该值必须为true。 当前仅以下region支持开启聚合： 华东-上海一、西南-贵阳一、华北-乌兰察布一、亚太-新加坡、华北-北京一、华北-北京四、华南-广州、华东-上海二、中国-香港。 **取值范围**： - true：表示开启聚合 - false：表示不开启聚合 **默认取值**： false
type RollupEnable struct {
}

func (o RollupEnable) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RollupEnable struct{}"
	}

	return strings.Join([]string{"RollupEnable", string(data)}, " ")
}
