package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// CreateClusterInstanceBody **参数解释**：创建集群时的实例配置。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type CreateClusterInstanceBody struct {

	// **参数解释**：节点类型。 **约束限制**：取值随引擎不同，需与集群引擎匹配。 **取值范围**：HBase取hmaster、regionserver。Doris和StarRocks均取frontend、backend。ClickHouse取server、zookeeper。 **默认取值**：不涉及
	InstanceType CreateClusterInstanceBodyInstanceType `json:"instance_type"`

	// **参数解释**：节点数量。 **约束限制**：具体上下限由所选引擎与节点类型决定。创建时按引擎校验：Doris与StarRocks的FE、BE下限为3；ClickHouse的Server下限为2。各引擎的上限受账号配额限制，最大不超过100。不同引擎对副本数有奇偶要求，不满足时创建失败。 **取值范围**：1-100。 **默认取值**：不涉及
	InstanceNum int32 `json:"instance_num"`

	// **参数解释**：节点规格，例如8U32G、16U64G。 **约束限制**：不涉及 **取值范围**：不涉及 **默认取值**：不涉及
	Flavor string `json:"flavor"`

	// **参数解释**：磁盘类型。 **约束限制**：条件必选，按节点类型与规格判定。HBase的HMaster不需要设置该字段。 **取值范围**：COMMON：普通IOHIGH：高IONORMALHIGH：通用型SSDULTRAHIGH：超高IOEXTREMEHIGH：极速型SSD **默认取值**：不涉及
	VolumeType *CreateClusterInstanceBodyVolumeType `json:"volume_type,omitempty"`

	// **参数解释**：单节点磁盘大小，单位GB。 **约束限制**：HBase的HMaster不需要设置该字段。创建时按引擎与节点类型校验上下限： - Doris和StarRocks的FE节点为200-2000 - Doris和StarRocks的BE节点为400-账号配额上限 - ClickHouse的Server为500-账号配额上限 - ClickHouse的ZooKeeper不超过1000 - HBase的RegionServer不超过30000  超出范围时创建失败。 **取值范围**：1-30000，必须为100的整数倍，实际取值受上述引擎与节点类型约束。 **默认取值**：不涉及
	VolumeSize *int32 `json:"volume_size,omitempty"`

	// **参数解释**：节点计费规格模式。 **约束限制**：可选。0 表示按规格（flavor）创建，1 表示按计算单元（CU）模式创建。 **取值范围**：0、1。 **默认取值**：0。
	FlavorType *string `json:"flavor_type,omitempty"`
}

func (o CreateClusterInstanceBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateClusterInstanceBody struct{}"
	}

	return strings.Join([]string{"CreateClusterInstanceBody", string(data)}, " ")
}

type CreateClusterInstanceBodyInstanceType struct {
	value string
}

type CreateClusterInstanceBodyInstanceTypeEnum struct {
	HMASTER      CreateClusterInstanceBodyInstanceType
	REGIONSERVER CreateClusterInstanceBodyInstanceType
	FRONTEND     CreateClusterInstanceBodyInstanceType
	BACKEND      CreateClusterInstanceBodyInstanceType
	SERVER       CreateClusterInstanceBodyInstanceType
	ZOOKEEPER    CreateClusterInstanceBodyInstanceType
}

func GetCreateClusterInstanceBodyInstanceTypeEnum() CreateClusterInstanceBodyInstanceTypeEnum {
	return CreateClusterInstanceBodyInstanceTypeEnum{
		HMASTER: CreateClusterInstanceBodyInstanceType{
			value: "hmaster",
		},
		REGIONSERVER: CreateClusterInstanceBodyInstanceType{
			value: "regionserver",
		},
		FRONTEND: CreateClusterInstanceBodyInstanceType{
			value: "frontend",
		},
		BACKEND: CreateClusterInstanceBodyInstanceType{
			value: "backend",
		},
		SERVER: CreateClusterInstanceBodyInstanceType{
			value: "server",
		},
		ZOOKEEPER: CreateClusterInstanceBodyInstanceType{
			value: "zookeeper",
		},
	}
}

func (c CreateClusterInstanceBodyInstanceType) Value() string {
	return c.value
}

func (c CreateClusterInstanceBodyInstanceType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CreateClusterInstanceBodyInstanceType) UnmarshalJSON(b []byte) error {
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

type CreateClusterInstanceBodyVolumeType struct {
	value string
}

type CreateClusterInstanceBodyVolumeTypeEnum struct {
	COMMON      CreateClusterInstanceBodyVolumeType
	HIGH        CreateClusterInstanceBodyVolumeType
	NORMALHIGH  CreateClusterInstanceBodyVolumeType
	ULTRAHIGH   CreateClusterInstanceBodyVolumeType
	EXTREMEHIGH CreateClusterInstanceBodyVolumeType
}

func GetCreateClusterInstanceBodyVolumeTypeEnum() CreateClusterInstanceBodyVolumeTypeEnum {
	return CreateClusterInstanceBodyVolumeTypeEnum{
		COMMON: CreateClusterInstanceBodyVolumeType{
			value: "COMMON",
		},
		HIGH: CreateClusterInstanceBodyVolumeType{
			value: "HIGH",
		},
		NORMALHIGH: CreateClusterInstanceBodyVolumeType{
			value: "NORMALHIGH",
		},
		ULTRAHIGH: CreateClusterInstanceBodyVolumeType{
			value: "ULTRAHIGH",
		},
		EXTREMEHIGH: CreateClusterInstanceBodyVolumeType{
			value: "EXTREMEHIGH",
		},
	}
}

func (c CreateClusterInstanceBodyVolumeType) Value() string {
	return c.value
}

func (c CreateClusterInstanceBodyVolumeType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CreateClusterInstanceBodyVolumeType) UnmarshalJSON(b []byte) error {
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
