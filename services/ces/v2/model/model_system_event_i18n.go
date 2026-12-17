package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// SystemEventI18n **参数解释**： 系统事件国际化信息。
type SystemEventI18n struct {

	// **参数解释**： 事件类别的国际化显示文本。 **取值范围**： 字符串类型，长度为1-128个字符。
	EventType *string `json:"event_type,omitempty"`

	// **参数解释**： 事件名称的中文显示文本。 **取值范围**： 字符串类型，长度为1-128个字符。
	EventName *string `json:"event_name,omitempty"`

	// **参数解释**： 云服务命名空间的国际化显示文本。 **取值范围**： 字符串类型，长度为1-128个字符。
	Namespace *string `json:"namespace,omitempty"`
}

func (o SystemEventI18n) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SystemEventI18n struct{}"
	}

	return strings.Join([]string{"SystemEventI18n", string(data)}, " ")
}
