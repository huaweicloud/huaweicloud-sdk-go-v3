package model

import (
	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/sdktime"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"
	"strings"
)

type ScheduledEventDetail struct {

	// **参数解释**: 事件类型。 **取值范围**:  - redeploy：重部署 - system-maintenance：系统维护 - localdisk-recovery：本地盘换盘 - unhealthy-maintenance: 亚健康维护
	Type string `json:"type"`

	// **参数解释**: 集群ID，可以从查询集群列表接口的响应中获取。 **取值范围**: 不涉及。
	ClusterId *string `json:"cluster_id,omitempty"`

	// **参数解释**: 超节点ID，可以从查询超节点列表接口的响应中获取。 **取值范围**: 不涉及。
	HypernodeId *string `json:"hypernode_id,omitempty"`

	// **参数解释**: 计划事件节点信息列表。 **取值范围**: 不涉及。
	NodeInfos []ScheduledEventNodeInfo `json:"node_infos"`

	// **参数解释**: 事件描述。 **取值范围**: 1~256个字符。
	Description *string `json:"description,omitempty"`

	// **参数解释**: 计划事件ID，可以从查询计划事件列表接口的响应中获取。 **取值范围**: 不涉及。
	Id string `json:"id"`

	// **参数解释**: 事件发布时间。 **取值范围**: 格式为yyyy-MM-dd'T'HH:mm:ss.SSSXXX。例如：2026-05-22T06:30:45.123Z。
	PublishTime *string `json:"publish_time,omitempty"`

	// **参数解释**: 事件开始时间。 **取值范围**: 格式为yyyy-MM-dd'T'HH:mm:ss.SSSXXX。例如：2026-05-22T06:30:45.123Z。
	StartTime *string `json:"start_time,omitempty"`

	// **参数解释**: 事件完成时间。 **取值范围**: 格式为yyyy-MM-dd'T'HH:mm:ss.SSSXXX。例如：2026-05-22T06:30:45.123Z。
	FinishTime *string `json:"finish_time,omitempty"`

	// **参数解释**: 事件计划执行开始时间。 **取值范围**: 格式为yyyy-MM-dd'T'HH:mm:ss.SSSXXX。例如：2026-05-22T06:30:45.123Z。
	NotBefore *sdktime.SdkTime `json:"not_before,omitempty"`

	// **参数解释**: 事件计划执行开始时间deadline。 **取值范围**: 格式为yyyy-MM-dd'T'HH:mm:ss.SSSXXX。例如：2026-05-22T06:30:45.123Z。
	NotBeforeDeadline *sdktime.SdkTime `json:"not_before_deadline,omitempty"`

	// **参数解释**: 事件状态。 **取值范围**:  - inquiring：待授权 - scheduled：待执行 - executing：执行中 - completed：已完成 - failed：失败 - canceled：已取消
	Status *ScheduledEventDetailStatus `json:"status,omitempty"`
}

func (o ScheduledEventDetail) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ScheduledEventDetail struct{}"
	}

	return strings.Join([]string{"ScheduledEventDetail", string(data)}, " ")
}

type ScheduledEventDetailStatus struct {
	value string
}

type ScheduledEventDetailStatusEnum struct {
	INQUIRING ScheduledEventDetailStatus
	SCHEDULED ScheduledEventDetailStatus
	EXECUTING ScheduledEventDetailStatus
	COMPLETED ScheduledEventDetailStatus
	FAILED    ScheduledEventDetailStatus
	CANCELED  ScheduledEventDetailStatus
}

func GetScheduledEventDetailStatusEnum() ScheduledEventDetailStatusEnum {
	return ScheduledEventDetailStatusEnum{
		INQUIRING: ScheduledEventDetailStatus{
			value: "inquiring",
		},
		SCHEDULED: ScheduledEventDetailStatus{
			value: "scheduled",
		},
		EXECUTING: ScheduledEventDetailStatus{
			value: "executing",
		},
		COMPLETED: ScheduledEventDetailStatus{
			value: "completed",
		},
		FAILED: ScheduledEventDetailStatus{
			value: "failed",
		},
		CANCELED: ScheduledEventDetailStatus{
			value: "canceled",
		},
	}
}

func (c ScheduledEventDetailStatus) Value() string {
	return c.value
}

func (c ScheduledEventDetailStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ScheduledEventDetailStatus) UnmarshalJSON(b []byte) error {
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
