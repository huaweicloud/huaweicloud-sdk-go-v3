package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// NotificationTemplate 通知模板信息
type NotificationTemplate struct {

	// **参数解释**： 通知内容模板类型。 **约束限制**： 不涉及。 **取值范围**： - sms:短信 - email: 邮件 - http(s)：http或者https - smn：SMN - welink：Welink - dingding：钉钉 - wechat：企业微信 - feishu：飞书 **默认取值**： 不涉及。
	NoticeType NotificationTemplateNoticeType `json:"notice_type"`

	// **参数解释**： 通知内容模板ID。 **约束限制**： 不涉及。 **取值范围**： 长度0到64字符。 **默认取值**： 不涉及。
	AlarmNotificationTemplateId string `json:"alarm_notification_template_id"`
}

func (o NotificationTemplate) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NotificationTemplate struct{}"
	}

	return strings.Join([]string{"NotificationTemplate", string(data)}, " ")
}

type NotificationTemplateNoticeType struct {
	value string
}

type NotificationTemplateNoticeTypeEnum struct {
	SMS      NotificationTemplateNoticeType
	EMAIL    NotificationTemplateNoticeType
	HTTP_S   NotificationTemplateNoticeType
	SMN      NotificationTemplateNoticeType
	WELINK   NotificationTemplateNoticeType
	DINGDING NotificationTemplateNoticeType
	WECHAT   NotificationTemplateNoticeType
	FEISHU   NotificationTemplateNoticeType
}

func GetNotificationTemplateNoticeTypeEnum() NotificationTemplateNoticeTypeEnum {
	return NotificationTemplateNoticeTypeEnum{
		SMS: NotificationTemplateNoticeType{
			value: "sms",
		},
		EMAIL: NotificationTemplateNoticeType{
			value: "email",
		},
		HTTP_S: NotificationTemplateNoticeType{
			value: "http(s)",
		},
		SMN: NotificationTemplateNoticeType{
			value: "smn",
		},
		WELINK: NotificationTemplateNoticeType{
			value: "welink",
		},
		DINGDING: NotificationTemplateNoticeType{
			value: "dingding",
		},
		WECHAT: NotificationTemplateNoticeType{
			value: "wechat",
		},
		FEISHU: NotificationTemplateNoticeType{
			value: "feishu",
		},
	}
}

func (c NotificationTemplateNoticeType) Value() string {
	return c.value
}

func (c NotificationTemplateNoticeType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *NotificationTemplateNoticeType) UnmarshalJSON(b []byte) error {
	myConverter := converter.StringConverterFactory("string")
	if myConverter == nil {
		return errors.New("unsupported StringConverter type: string")
	}

	interf, err := myConverter.CovertStringToInterface(strings.Trim(string(b[:]), "\""))
	if err != nil {
		return err
	}

	if val, ok := interf.(string); ok {
		c.value = val
		return nil
	} else {
		return errors.New("convert enum data to string error")
	}
}
