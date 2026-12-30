package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// InstanceTypeFlavorGroup **参数解释**：某一种节点类型下的规格与磁盘类型。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type InstanceTypeFlavorGroup struct {

	// **参数解释**：节点类型。 **取值范围**：hbase的节点类型为hmaster、regionserverdoris的节点类型为frontend、backendstarrocks的节点类型为frontend、backendclickhouse的节点类型为server、zookeeper
	InstanceType InstanceTypeFlavorGroupInstanceType `json:"instance_type"`

	// **参数解释**：该节点类型可创建的节点数量范围。 **取值范围**：例如“3-100”的区间字符串。
	InstanceNumRange string `json:"instance_num_range"`

	// **参数解释**：该节点类型可选的磁盘类型列表，每种类型带有各可用区的售卖状态。 **取值范围**：数组元素个数0-32。
	VolumeTypes []VolumeTypeDetail `json:"volume_types"`

	// **参数解释**：该节点类型下的规格列表。 **取值范围**：数组元素个数0-1024。
	Flavors []FlavorDetail `json:"flavors"`
}

func (o InstanceTypeFlavorGroup) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "InstanceTypeFlavorGroup struct{}"
	}

	return strings.Join([]string{"InstanceTypeFlavorGroup", string(data)}, " ")
}

type InstanceTypeFlavorGroupInstanceType struct {
	value string
}

type InstanceTypeFlavorGroupInstanceTypeEnum struct {
	HMASTER      InstanceTypeFlavorGroupInstanceType
	REGIONSERVER InstanceTypeFlavorGroupInstanceType
	FRONTEND     InstanceTypeFlavorGroupInstanceType
	BACKEND      InstanceTypeFlavorGroupInstanceType
	SERVER       InstanceTypeFlavorGroupInstanceType
	ZOOKEEPER    InstanceTypeFlavorGroupInstanceType
}

func GetInstanceTypeFlavorGroupInstanceTypeEnum() InstanceTypeFlavorGroupInstanceTypeEnum {
	return InstanceTypeFlavorGroupInstanceTypeEnum{
		HMASTER: InstanceTypeFlavorGroupInstanceType{
			value: "hmaster",
		},
		REGIONSERVER: InstanceTypeFlavorGroupInstanceType{
			value: "regionserver",
		},
		FRONTEND: InstanceTypeFlavorGroupInstanceType{
			value: "frontend",
		},
		BACKEND: InstanceTypeFlavorGroupInstanceType{
			value: "backend",
		},
		SERVER: InstanceTypeFlavorGroupInstanceType{
			value: "server",
		},
		ZOOKEEPER: InstanceTypeFlavorGroupInstanceType{
			value: "zookeeper",
		},
	}
}

func (c InstanceTypeFlavorGroupInstanceType) Value() string {
	return c.value
}

func (c InstanceTypeFlavorGroupInstanceType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *InstanceTypeFlavorGroupInstanceType) UnmarshalJSON(b []byte) error {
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
