package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateOneClickAlarmNotificationsRequest Request Object
type UpdateOneClickAlarmNotificationsRequest struct {

	// **参数解释**： 一键告警ID，通过[[查询一键告警列表](https://support.huaweicloud.com/api-ces/ListOneClickAlarms.html)](tag:hc)[[查询一键告警列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ListOneClickAlarms.html)](tag:hk)[[查询一键告警列表](https://support.huaweicloud.com/eu/api-ces/ListOneClickAlarms.html)](tag:hws_eu)[[查询一键告警列表](ListOneClickAlarms.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)接口获取一键告警ID。 **约束限制**： 不涉及。 **取值范围**： 长度为1到64个字符。只能包含字母和数字。 **默认取值**： 不涉及。
	OneClickAlarmId string `json:"one_click_alarm_id"`

	Body *UpdateOneClickAlarmNotificationsRequestBody `json:"body,omitempty"`
}

func (o UpdateOneClickAlarmNotificationsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateOneClickAlarmNotificationsRequest struct{}"
	}

	return strings.Join([]string{"UpdateOneClickAlarmNotificationsRequest", string(data)}, " ")
}
