package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

type ScheduledEvent struct {

	// **参数解释**: 事件类型。 **取值范围**:  - redeploy：重部署 - system-maintenance：系统维护 - localdisk-recovery：本地盘换盘 - unhealthy-maintenance: 亚健康维护
	Type ScheduledEventType `json:"type"`

	// **参数解释**: 集群ID，可以从查询集群列表接口的响应中获取。 **取值范围**: 不涉及。
	ClusterId *string `json:"cluster_id,omitempty"`

	// **参数解释**: 超节点ID，可以从查询超节点列表接口的响应中获取。 **取值范围**: 不涉及。
	HypernodeId *string `json:"hypernode_id,omitempty"`

	// **参数解释**: 计划事件节点信息列表。 **取值范围**: 不涉及。
	NodeInfos []ScheduledEventNodeInfo `json:"node_infos"`

	// **参数解释**: 事件描述。 **取值范围**: 1~256个字符。
	Description *string `json:"description,omitempty"`
}

func (o ScheduledEvent) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ScheduledEvent struct{}"
	}

	return strings.Join([]string{"ScheduledEvent", string(data)}, " ")
}

type ScheduledEventType struct {
	value string
}

type ScheduledEventTypeEnum struct {
	REDEPLOY              ScheduledEventType
	SYSTEM_MAINTENANCE    ScheduledEventType
	LOCALDISK_RECOVERY    ScheduledEventType
	UNHEALTHY_MAINTENANCE ScheduledEventType
}

func GetScheduledEventTypeEnum() ScheduledEventTypeEnum {
	return ScheduledEventTypeEnum{
		REDEPLOY: ScheduledEventType{
			value: "redeploy",
		},
		SYSTEM_MAINTENANCE: ScheduledEventType{
			value: "system-maintenance",
		},
		LOCALDISK_RECOVERY: ScheduledEventType{
			value: "localdisk-recovery",
		},
		UNHEALTHY_MAINTENANCE: ScheduledEventType{
			value: "unhealthy-maintenance",
		},
	}
}

func (c ScheduledEventType) Value() string {
	return c.value
}

func (c ScheduledEventType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ScheduledEventType) UnmarshalJSON(b []byte) error {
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
