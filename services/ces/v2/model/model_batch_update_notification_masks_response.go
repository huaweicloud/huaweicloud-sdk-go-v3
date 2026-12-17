package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchUpdateNotificationMasksResponse Response Object
type BatchUpdateNotificationMasksResponse struct {

	// **参数解释**： 创建成功的关联ID列表。
	RelationIds *[]string `json:"relation_ids,omitempty"`

	// **参数解释**： 屏蔽规则ID，通过[[查询告警通知屏蔽列表](https://support.huaweicloud.com/api-ces/ListNotificationMasks.html)](tag:hc)[[查询告警通知屏蔽列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ListNotificationMasks.html)](tag:hk)[[查询告警通知屏蔽列表](https://support.huaweicloud.com/eu/api-ces/ListNotificationMasks.html)](tag:hws_eu)[[查询告警通知屏蔽列表](ListNotificationMasks.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)接口获取屏蔽规则ID。 > 创建时relation_type=ALARM_RULE时，所创建的告警屏蔽只属于告警规则，与其他类型的通知屏蔽不同，不在告警屏蔽页面显示，返回体中通知屏蔽ID（notification_mask_id）固定为空。  **取值范围**： 以nm开头，后跟0到62位字母或数字。
	NotificationMaskId *string `json:"notification_mask_id,omitempty"`
	HttpStatusCode     int     `json:"-"`
}

func (o BatchUpdateNotificationMasksResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchUpdateNotificationMasksResponse struct{}"
	}

	return strings.Join([]string{"BatchUpdateNotificationMasksResponse", string(data)}, " ")
}
