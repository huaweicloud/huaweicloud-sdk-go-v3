package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/sdktime"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowAlarmTemplateResponse Response Object
type ShowAlarmTemplateResponse struct {

	// **参数解释**： 告警模板的ID。 **取值范围**： 以at开头，后跟字母、数字，长度为2到64个字符。
	TemplateId *string `json:"template_id,omitempty"`

	// **参数解释**： 告警模板的名称。 **取值范围**： 可包含字母、数字、汉字、_、-、(、)、.、空格，长度为1到128个字符。
	TemplateName *string `json:"template_name,omitempty"`

	TemplateType *TemplateType `json:"template_type,omitempty"`

	TemplateLevel *TemplateLevel `json:"template_level,omitempty"`

	// **参数解释**： 告警模板的创建时间 2006-01-02T15:04:05.000Z **取值范围**： 不涉及。
	CreateTime *sdktime.SdkTime `json:"create_time,omitempty"`

	// **参数解释**： 告警模板的描述。 **取值范围**： 长度范围0到256。
	TemplateDescription *string `json:"template_description,omitempty"`

	// 告警模板策略列表
	Policies       *[]AlarmTemplatePolicies `json:"policies,omitempty"`
	HttpStatusCode int                      `json:"-"`
}

func (o ShowAlarmTemplateResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowAlarmTemplateResponse struct{}"
	}

	return strings.Join([]string{"ShowAlarmTemplateResponse", string(data)}, " ")
}
