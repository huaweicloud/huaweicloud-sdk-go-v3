package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListScheduledEventsRequest Request Object
type ListScheduledEventsRequest struct {

	// **参数解释**: 计划事件ID，可以从查询计划事件列表接口的响应中获取。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	Id *string `json:"id,omitempty"`

	// **参数解释**: 事件类型。 **约束限制**: 不涉及。 **取值范围**:  - redeploy：重部署 - system-maintenance：系统维护 - localdisk-recovery：本地盘换盘 - unhealthy-maintenance: 亚健康维护  **默认取值**: 不涉及。
	Type *[]ListScheduledEventsRequestType `json:"type,omitempty"`

	// **参数解释**: 事件状态。 **约束限制**: 不涉及。 **取值范围**:  - inquiring：待授权 - scheduled：待执行 - executing：执行中 - completed：已完成 - failed：失败 - canceled：已取消  **默认取值**: 不涉及。
	Status *[]ListScheduledEventsRequestStatus `json:"status,omitempty"`

	// **参数解释**: 集群唯一标识UUID。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	ClusterId *string `json:"cluster_id,omitempty"`

	// **参数解释**: 超节点ID，可以从查询超节点列表接口的响应中获取。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	HypernodeId *[]string `json:"hypernode_id,omitempty"`

	// **参数解释**: 分页查询单页记录数量。 **约束限制**: 不涉及。 **取值范围**: 1~100。 **默认取值**: 20。
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**: 分页标记，本次请求获取该标记后的资源，base64编码。 **约束限制**: 不涉及。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	Marker *string `json:"marker,omitempty"`

	// **参数解释**: 超节点下节点ID，可以从查询节点列表接口的响应中获取。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	NodeId *[]string `json:"node_id,omitempty"`
}

func (o ListScheduledEventsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListScheduledEventsRequest struct{}"
	}

	return strings.Join([]string{"ListScheduledEventsRequest", string(data)}, " ")
}

type ListScheduledEventsRequestType struct {
	value string
}

type ListScheduledEventsRequestTypeEnum struct {
	REDEPLOY              ListScheduledEventsRequestType
	SYSTEM_MAINTENANCE    ListScheduledEventsRequestType
	LOCALDISK_RECOVERY    ListScheduledEventsRequestType
	UNHEALTHY_MAINTENANCE ListScheduledEventsRequestType
}

func GetListScheduledEventsRequestTypeEnum() ListScheduledEventsRequestTypeEnum {
	return ListScheduledEventsRequestTypeEnum{
		REDEPLOY: ListScheduledEventsRequestType{
			value: "redeploy",
		},
		SYSTEM_MAINTENANCE: ListScheduledEventsRequestType{
			value: "system-maintenance",
		},
		LOCALDISK_RECOVERY: ListScheduledEventsRequestType{
			value: "localdisk-recovery",
		},
		UNHEALTHY_MAINTENANCE: ListScheduledEventsRequestType{
			value: "unhealthy-maintenance",
		},
	}
}

func (c ListScheduledEventsRequestType) Value() string {
	return c.value
}

func (c ListScheduledEventsRequestType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListScheduledEventsRequestType) UnmarshalJSON(b []byte) error {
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

type ListScheduledEventsRequestStatus struct {
	value string
}

type ListScheduledEventsRequestStatusEnum struct {
	INQUIRING ListScheduledEventsRequestStatus
	SCHEDULED ListScheduledEventsRequestStatus
	EXECUTING ListScheduledEventsRequestStatus
	COMPLETED ListScheduledEventsRequestStatus
	FAILED    ListScheduledEventsRequestStatus
	CANCELED  ListScheduledEventsRequestStatus
}

func GetListScheduledEventsRequestStatusEnum() ListScheduledEventsRequestStatusEnum {
	return ListScheduledEventsRequestStatusEnum{
		INQUIRING: ListScheduledEventsRequestStatus{
			value: "inquiring",
		},
		SCHEDULED: ListScheduledEventsRequestStatus{
			value: "scheduled",
		},
		EXECUTING: ListScheduledEventsRequestStatus{
			value: "executing",
		},
		COMPLETED: ListScheduledEventsRequestStatus{
			value: "completed",
		},
		FAILED: ListScheduledEventsRequestStatus{
			value: "failed",
		},
		CANCELED: ListScheduledEventsRequestStatus{
			value: "canceled",
		},
	}
}

func (c ListScheduledEventsRequestStatus) Value() string {
	return c.value
}

func (c ListScheduledEventsRequestStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListScheduledEventsRequestStatus) UnmarshalJSON(b []byte) error {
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
