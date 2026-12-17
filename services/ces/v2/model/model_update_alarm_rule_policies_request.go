package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateAlarmRulePoliciesRequest Request Object
type UpdateAlarmRulePoliciesRequest struct {

	// **参数解释**： 告警规则ID，通过[[查询告警规则列表（推荐）](https://support.huaweicloud.com/api-ces/ListAlarmRules.html)](tag:hc)[[查询告警规则列表（推荐）](https://support.huaweicloud.com/intl/zh-cn/api-ces/ListAlarmRules.html)](tag:hk)[[查询告警规则列表（推荐）](https://support.huaweicloud.com/eu/api-ces/ListAlarmRules.html)](tag:hws_eu)[[查询告警规则列表（推荐）](ListAlarmRules.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)接口获取告警规则ID。 **约束限制**： 不涉及。 **取值范围**： 以al开头，只能由大写字母、小写字母、数字组成，且长度为24个字符。 **默认取值**： 不涉及。
	AlarmId string `json:"alarm_id"`

	Body *UpdateAlarmRulePoliciesReqBodyV2 `json:"body,omitempty"`
}

func (o UpdateAlarmRulePoliciesRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateAlarmRulePoliciesRequest struct{}"
	}

	return strings.Join([]string{"UpdateAlarmRulePoliciesRequest", string(data)}, " ")
}
