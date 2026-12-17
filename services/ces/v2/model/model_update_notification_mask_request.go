package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateNotificationMaskRequest Request Object
type UpdateNotificationMaskRequest struct {

	// **参数解释**： 屏蔽规则ID，通过[[查询告警通知屏蔽列表](https://support.huaweicloud.com/api-ces/ListNotificationMasks.html)](tag:hc)[[查询告警通知屏蔽列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ListNotificationMasks.html)](tag:hk)[[查询告警通知屏蔽列表](https://support.huaweicloud.com/eu/api-ces/ListNotificationMasks.html)](tag:hws_eu)[[查询告警通知屏蔽列表](ListNotificationMasks.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)接口获取屏蔽规则ID。    **约束限制**： 不涉及。 **取值范围**： 只能包含字母、数字，长度为1到64个字符。           **默认取值**： 不涉及。
	NotificationMaskId string `json:"notification_mask_id"`

	Body *UpdateNotificationMasksRequestBody `json:"body,omitempty"`
}

func (o UpdateNotificationMaskRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateNotificationMaskRequest struct{}"
	}

	return strings.Join([]string{"UpdateNotificationMaskRequest", string(data)}, " ")
}
