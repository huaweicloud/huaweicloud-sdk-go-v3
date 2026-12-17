package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ClusterInstanceDetail 单个实例（分片）的节点信息。
type ClusterInstanceDetail struct {

	// **参数解释**：实例名称。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
	InstanceName string `json:"instance_name"`

	// **参数解释**：实例业务 IP。 **约束限制**：不涉及。 **取值范围**：IPv4 点分十进制地址。 **默认取值**：不涉及。
	InstanceIp string `json:"instance_ip"`

	// **参数解释**：实例ID。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
	InstanceId string `json:"instance_id"`

	// **参数解释**：节点类型。 **约束限制**：不涉及。 **取值范围**：hmaster 表示 HBase 主节点；regionserver 表示 HBase 数据节点； zookeeper 表示 ZooKeeper 协调节点（HBase 与 ClickHouse 共用）；backend 表示 Doris、StarRocks 的后端节点； frontend 表示 Doris、StarRocks 的前端节点；server 表示 ClickHouse 服务节点。 **默认取值**：不涉及。
	InstanceType ClusterInstanceDetailInstanceType `json:"instance_type"`

	// **参数解释**：是否为主节点。 **约束限制**：不涉及。 **取值范围**：true、false。 **默认取值**：false。
	IsMasterNode bool `json:"is_master_node"`

	// **参数解释**：是否参与最近一次缩容。 **约束限制**：不涉及。 **取值范围**：true、false。 **默认取值**：false。
	IsLastDecommissed *bool `json:"is_last_decommissed,omitempty"`

	// **参数解释**：最近一次缩容的状态。 **约束限制**：不涉及。 **取值范围**：200（缩容成功）、300（缩容失败）。 **默认取值**：不涉及。
	LastDecommissedStatus *string `json:"last_decommissed_status,omitempty"`
}

func (o ClusterInstanceDetail) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ClusterInstanceDetail struct{}"
	}

	return strings.Join([]string{"ClusterInstanceDetail", string(data)}, " ")
}

type ClusterInstanceDetailInstanceType struct {
	value string
}

type ClusterInstanceDetailInstanceTypeEnum struct {
	FRONTEND     ClusterInstanceDetailInstanceType
	BACKEND      ClusterInstanceDetailInstanceType
	SERVER       ClusterInstanceDetailInstanceType
	ZOOKEEPER    ClusterInstanceDetailInstanceType
	REGIONSERVER ClusterInstanceDetailInstanceType
	HMASTER      ClusterInstanceDetailInstanceType
}

func GetClusterInstanceDetailInstanceTypeEnum() ClusterInstanceDetailInstanceTypeEnum {
	return ClusterInstanceDetailInstanceTypeEnum{
		FRONTEND: ClusterInstanceDetailInstanceType{
			value: "frontend",
		},
		BACKEND: ClusterInstanceDetailInstanceType{
			value: "backend",
		},
		SERVER: ClusterInstanceDetailInstanceType{
			value: "server",
		},
		ZOOKEEPER: ClusterInstanceDetailInstanceType{
			value: "zookeeper",
		},
		REGIONSERVER: ClusterInstanceDetailInstanceType{
			value: "regionserver",
		},
		HMASTER: ClusterInstanceDetailInstanceType{
			value: "hmaster",
		},
	}
}

func (c ClusterInstanceDetailInstanceType) Value() string {
	return c.value
}

func (c ClusterInstanceDetailInstanceType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ClusterInstanceDetailInstanceType) UnmarshalJSON(b []byte) error {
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
