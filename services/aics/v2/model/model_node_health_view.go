package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// NodeHealthView 节点健康状态视图
type NodeHealthView struct {

	// **参数解释**: 节点唯一标识UUID。 **约束限制**: 不涉及。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	NodeId string `json:"node_id"`

	// **参数解释**: 超节点唯一标识UUID。 **约束限制**: A5 Server节点（昇腾节点模式）无超节点归属，该字段返回null。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。 **默认取值**: 不涉及。
	HypernodeId *string `json:"hypernode_id,omitempty"`

	// **参数解释**: 节点健康状态 **取值范围**:  - healthy：健康 - sub_healthy：亚健康 - faulty：故障 - maintaining：运维中
	HealthStatus NodeHealthViewHealthStatus `json:"health_status"`
}

func (o NodeHealthView) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "NodeHealthView struct{}"
	}

	return strings.Join([]string{"NodeHealthView", string(data)}, " ")
}

type NodeHealthViewHealthStatus struct {
	value string
}

type NodeHealthViewHealthStatusEnum struct {
	HEALTHY     NodeHealthViewHealthStatus
	SUB_HEALTHY NodeHealthViewHealthStatus
	FAULTY      NodeHealthViewHealthStatus
	MAINTAINING NodeHealthViewHealthStatus
}

func GetNodeHealthViewHealthStatusEnum() NodeHealthViewHealthStatusEnum {
	return NodeHealthViewHealthStatusEnum{
		HEALTHY: NodeHealthViewHealthStatus{
			value: "healthy",
		},
		SUB_HEALTHY: NodeHealthViewHealthStatus{
			value: "sub_healthy",
		},
		FAULTY: NodeHealthViewHealthStatus{
			value: "faulty",
		},
		MAINTAINING: NodeHealthViewHealthStatus{
			value: "maintaining",
		},
	}
}

func (c NodeHealthViewHealthStatus) Value() string {
	return c.value
}

func (c NodeHealthViewHealthStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *NodeHealthViewHealthStatus) UnmarshalJSON(b []byte) error {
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
