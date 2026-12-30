package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ClusterInstanceDetail **参数解释**：单个实例（分片）的节点信息。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type ClusterInstanceDetail struct {

	// **参数解释**：实例名称。 **取值范围**：长度为1-64个字符。
	InstanceName string `json:"instance_name"`

	// **参数解释**：实例业务IP。 **取值范围**：IPv4点分十进制地址。
	InstanceIp string `json:"instance_ip"`

	// **参数解释**：实例ID。 **取值范围**：长度为1-64个字符。
	InstanceId string `json:"instance_id"`

	// **参数解释**：节点类型。 **取值范围**： - hmaster：HBase主节点 - regionserver：HBase数据节点 - zookeeper：ZooKeeper协调节点（HBase与ClickHouse共用） - backend：Doris、StarRocks的BE节点 - frontend：Doris、StarRocks的FE节点 - server：ClickHouse服务节点
	InstanceType ClusterInstanceDetailInstanceType `json:"instance_type"`

	// **参数解释**：是否为主节点。 **取值范围**： - true：主节点 - false：非主节点
	IsMasterNode bool `json:"is_master_node"`

	// **参数解释**：是否参与最近一次缩容。 **取值范围**： - true：参与最近一次缩容 - false：未参与最近一次缩容
	IsLastDecommissed *bool `json:"is_last_decommissed,omitempty"`

	// **参数解释**：最近一次缩容的状态。 **取值范围**：100：缩容中150：等待校验200：缩容成功300：缩容失败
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
