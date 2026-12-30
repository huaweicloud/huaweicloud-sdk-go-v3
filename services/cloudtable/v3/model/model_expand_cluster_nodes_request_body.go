package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ExpandClusterNodesRequestBody **参数解释**：节点扩容请求体。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type ExpandClusterNodesRequestBody struct {

	// **参数解释**：扩容的节点类型。 **约束限制**：不涉及 **取值范围**： - frontend：Doris、StarRocks的FE节点 - backend：Doris、StarRocks的BE节点 - regionserver：HBase的RegionServer节点 - hmaster：HBase的HMaster节点 - server：ClickHouse的Server节点 - zookeeper：ClickHouse的ZooKeeper节点  **默认取值**：不涉及
	InstanceType ExpandClusterNodesRequestBodyInstanceType `json:"instance_type"`

	// **参数解释**：扩容后该组件类型的节点总数，不是本次新增的数量。 **约束限制**：不涉及 **取值范围**：1-100，必须大于当前节点数，否则请求会被拒绝。上限由引擎决定：HBase不超过100。ClickHouse的server节点不超过账号配额允许的节点数上限。Doris与StarRocks的FE、BE分别不超过各自账号配额允许的节点数上限。Doris与StarRocks的FE节点数必须为奇数。 **默认取值**：不涉及
	NodeNum int32 `json:"node_num"`
}

func (o ExpandClusterNodesRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ExpandClusterNodesRequestBody struct{}"
	}

	return strings.Join([]string{"ExpandClusterNodesRequestBody", string(data)}, " ")
}

type ExpandClusterNodesRequestBodyInstanceType struct {
	value string
}

type ExpandClusterNodesRequestBodyInstanceTypeEnum struct {
	FRONTEND     ExpandClusterNodesRequestBodyInstanceType
	BACKEND      ExpandClusterNodesRequestBodyInstanceType
	REGIONSERVER ExpandClusterNodesRequestBodyInstanceType
	HMASTER      ExpandClusterNodesRequestBodyInstanceType
	SERVER       ExpandClusterNodesRequestBodyInstanceType
	ZOOKEEPER    ExpandClusterNodesRequestBodyInstanceType
}

func GetExpandClusterNodesRequestBodyInstanceTypeEnum() ExpandClusterNodesRequestBodyInstanceTypeEnum {
	return ExpandClusterNodesRequestBodyInstanceTypeEnum{
		FRONTEND: ExpandClusterNodesRequestBodyInstanceType{
			value: "frontend",
		},
		BACKEND: ExpandClusterNodesRequestBodyInstanceType{
			value: "backend",
		},
		REGIONSERVER: ExpandClusterNodesRequestBodyInstanceType{
			value: "regionserver",
		},
		HMASTER: ExpandClusterNodesRequestBodyInstanceType{
			value: "hmaster",
		},
		SERVER: ExpandClusterNodesRequestBodyInstanceType{
			value: "server",
		},
		ZOOKEEPER: ExpandClusterNodesRequestBodyInstanceType{
			value: "zookeeper",
		},
	}
}

func (c ExpandClusterNodesRequestBodyInstanceType) Value() string {
	return c.value
}

func (c ExpandClusterNodesRequestBodyInstanceType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ExpandClusterNodesRequestBodyInstanceType) UnmarshalJSON(b []byte) error {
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
