package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type Notification struct {

	// **参数解释**： 告警通知类型。 **约束限制**： 不涉及 **取值范围**： - notification：联系组或主题订阅 - autoscaling：AS通知，只在AS中使用 **默认取值**： 不涉及
	Type string `json:"type"`

	// **参数解释**： 告警状态发生变化时，被通知对象的列表。topicUrn可从SMN获取，具体操作请参考《消息通知服务API参考》中“[查询主题列表](tag:hc,hk,hws_eu,ax,cmcc,ctc,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)[[查询主题列表](https://docs.sc.otc.t-systems.com/simple-message-notification/api-ref/apis/topic_operations/querying_topics.html#en-us-topic-0036016755)](tag:hcso_dt)[[查询主题列表](https://docs.otc.t-systems.com/simple-message-notification/api-ref/apis/topic_operations/querying_topics.html#en-us-topic-0036016755)](tag:dt,dt_test)”章节。 **约束限制**： 通知对象ID最多可以配置20个。 > 若alarm_action_enabled为true，对应的alarm_actions、ok_actions至少有一个不能为空。若alarm_actions、ok_actions同时存在时，notificationList值保持一致。
	NotificationList []string `json:"notificationList"`
}

func (o Notification) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Notification struct{}"
	}

	return strings.Join([]string{"Notification", string(data)}, " ")
}
