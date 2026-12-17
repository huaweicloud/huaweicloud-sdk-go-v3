package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// MaskName **参数解释**： 屏蔽规则名称。    **约束限制**： 不涉及。 **取值范围**： 只能为字母、数字、汉字、-、_，长度为1到64个字符；relation_type为ALARM_RULE且mask_name未设置参数值时，会将其默认为ces-alarm-auto-mask-{relation_id}，如：ces-alarm-auto-mask-al260110T163723S8DUtBVrM    **默认取值**： 不涉及。
type MaskName struct {
}

func (o MaskName) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "MaskName struct{}"
	}

	return strings.Join([]string{"MaskName", string(data)}, " ")
}
