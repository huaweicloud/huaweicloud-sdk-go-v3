package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

type AlarmHistoryItemV2OkActions struct {

	// **参数解释**： 通知类型。 **取值范围**： - notification：联系组或主题订阅。 - contact：云账号联系人。 - contactGroup：（**已废弃**）通知组。 - autoscaling：AS通知，只在AS中使用。 - groupwatch：**已废弃**，不推荐使用。 - ecsRecovery：**已废弃**，不推荐使用。 - iecAction：**已废弃**，不推荐使用。
	Type *AlarmHistoryItemV2OkActionsType `json:"type,omitempty"`

	// **参数解释**： 告警状态发生变化时，被通知对象的列表。topicUrn可从SMN获取，具体操作请参考《消息通知服务API参考》中“[查询主题列表](tag:hc,hk,hws_eu,ax,cmcc,ctc,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)[[查询主题列表](https://docs.sc.otc.t-systems.com/simple-message-notification/api-ref/apis/topic_operations/querying_topics.html#en-us-topic-0036016755)](tag:hcso_dt)[[查询主题列表](https://docs.otc.t-systems.com/simple-message-notification/api-ref/apis/topic_operations/querying_topics.html#en-us-topic-0036016755)](tag:dt,dt_test)”章节。
	NotificationList *[]string `json:"notification_list,omitempty"`
}

func (o AlarmHistoryItemV2OkActions) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AlarmHistoryItemV2OkActions struct{}"
	}

	return strings.Join([]string{"AlarmHistoryItemV2OkActions", string(data)}, " ")
}

type AlarmHistoryItemV2OkActionsType struct {
	value string
}

type AlarmHistoryItemV2OkActionsTypeEnum struct {
	NOTIFICATION  AlarmHistoryItemV2OkActionsType
	AUTOSCALING   AlarmHistoryItemV2OkActionsType
	GROUPWATCH    AlarmHistoryItemV2OkActionsType
	ECS_RECOVERY  AlarmHistoryItemV2OkActionsType
	CONTACT       AlarmHistoryItemV2OkActionsType
	CONTACT_GROUP AlarmHistoryItemV2OkActionsType
	IEC_ACTION    AlarmHistoryItemV2OkActionsType
}

func GetAlarmHistoryItemV2OkActionsTypeEnum() AlarmHistoryItemV2OkActionsTypeEnum {
	return AlarmHistoryItemV2OkActionsTypeEnum{
		NOTIFICATION: AlarmHistoryItemV2OkActionsType{
			value: "notification",
		},
		AUTOSCALING: AlarmHistoryItemV2OkActionsType{
			value: "autoscaling",
		},
		GROUPWATCH: AlarmHistoryItemV2OkActionsType{
			value: "groupwatch",
		},
		ECS_RECOVERY: AlarmHistoryItemV2OkActionsType{
			value: "ecsRecovery",
		},
		CONTACT: AlarmHistoryItemV2OkActionsType{
			value: "contact",
		},
		CONTACT_GROUP: AlarmHistoryItemV2OkActionsType{
			value: "contactGroup",
		},
		IEC_ACTION: AlarmHistoryItemV2OkActionsType{
			value: "iecAction",
		},
	}
}

func (c AlarmHistoryItemV2OkActionsType) Value() string {
	return c.value
}

func (c AlarmHistoryItemV2OkActionsType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *AlarmHistoryItemV2OkActionsType) UnmarshalJSON(b []byte) error {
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
