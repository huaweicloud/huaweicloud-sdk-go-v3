package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

type NotificationResp struct {

	// **参数解释**： 通知类型。 **取值范围**： - notification：联系组或主题订阅。 - contact：云账号联系人。 - contactGroup：（**已废弃**）通知组。 - autoscaling：AS通知，只在AS中使用，不推荐客户使用。 - groupwatch：**已废弃**，不推荐使用。 - ecsRecovery：**已废弃**，不推荐使用。 - iecAction：**已废弃**，不推荐使用。
	Type *NotificationRespType `json:"type,omitempty"`

	// **参数解释**： 告警状态发生变化时，被通知对象的列表。topicUrn可从SMN获取，具体操作请参《消息通知服务API参考》中[查询主题列表](tag:hc,hk,hws_eu,ax,cmcc,ctc,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)[[查询主题列表](https://support.huaweicloud.com/api-smn/smn_api_51004.html)](tag:hc)[[查询主题列表](https://support.huaweicloud.com/intl/zh-cn/api-smn/smn_api_51004.html)](tag:hk)[[查询主题列表](https://support.huaweicloud.com/eu/api-smn/smn_api_51004.html)](tag:hws_eu)[[查询主题列表](https://docs.otc.t-systems.com/api/smn/en-us_topic_0036016755.html)](tag:hws_eu)[[查询主题列表](https://docs.otc.t-systems.com/simple-message-notification/api-ref/apis/topic_operations/querying_topics.html#en-us-topic-0036016755)](tag:dt,dt_test)章节。
	NotificationList *[]string `json:"notification_list,omitempty"`
}

func (o NotificationResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NotificationResp struct{}"
	}

	return strings.Join([]string{"NotificationResp", string(data)}, " ")
}

type NotificationRespType struct {
	value string
}

type NotificationRespTypeEnum struct {
	NOTIFICATION  NotificationRespType
	AUTOSCALING   NotificationRespType
	GROUPWATCH    NotificationRespType
	ECS_RECOVERY  NotificationRespType
	CONTACT       NotificationRespType
	CONTACT_GROUP NotificationRespType
	IEC_ACTION    NotificationRespType
}

func GetNotificationRespTypeEnum() NotificationRespTypeEnum {
	return NotificationRespTypeEnum{
		NOTIFICATION: NotificationRespType{
			value: "notification",
		},
		AUTOSCALING: NotificationRespType{
			value: "autoscaling",
		},
		GROUPWATCH: NotificationRespType{
			value: "groupwatch",
		},
		ECS_RECOVERY: NotificationRespType{
			value: "ecsRecovery",
		},
		CONTACT: NotificationRespType{
			value: "contact",
		},
		CONTACT_GROUP: NotificationRespType{
			value: "contactGroup",
		},
		IEC_ACTION: NotificationRespType{
			value: "iecAction",
		},
	}
}

func (c NotificationRespType) Value() string {
	return c.value
}

func (c NotificationRespType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *NotificationRespType) UnmarshalJSON(b []byte) error {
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
