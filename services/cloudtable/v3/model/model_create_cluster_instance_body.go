package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// CreateClusterInstanceBody 创建集群时的实例配置。
type CreateClusterInstanceBody struct {

	// **参数解释**：节点类型。 **约束限制**：必选，不允许空白；取值随引擎不同，需与集群引擎匹配。 **取值范围**：hbase 取 hmaster、regionserver； - doris 与 starrocks 均取 frontend、backend； - clickhouse 取 server； 元数据节点取 zookeeper。 **默认取值**：不涉及。
	InstanceType CreateClusterInstanceBodyInstanceType `json:"instance_type"`

	// **参数解释**：节点数量。 **约束限制**：必选，至少 1 个；具体上下限由所选引擎与节点类型决定，取值来源为规格查询接口返回的 instance_num_range。 创建时按引擎校验：Doris 与 StarRocks 的 FE、BE 下限为 3，Doris 的 BE 上限为 100，ClickHouse 的 server 下限为 2， 各引擎的上限受账号配额限制，可通过规格查询接口获取。 不同引擎对副本数有奇偶要求，不满足时创建失败。 **取值范围**：1-100，实际取值受上述引擎约束。 **默认取值**：不涉及。
	InstanceNum int32 `json:"instance_num"`

	// **参数解释**：节点规格，例如 8U32G、16U64G。 **约束限制**：flavor_type 为 0（规格模式）时必填，需在所选引擎的规格清单内。 **取值范围**：形如 8U32G，由 CPU 核数加大写 U、内存大小加大写 G 组成，例如 8U32G、16U64G。 **默认取值**：不涉及。
	Flavor string `json:"flavor"`

	// **参数解释**：磁盘类型。 **约束限制**：条件必选，按节点类型与规格判定： HBase 的 hmaster 不需要设置该字段； ClickHouse 的 server 节点必须设置，缺失时返回 ClickHouse.4252（volume type is empty）； 命中免费规格的节点必须设置且取值固定，Doris 免费 frontend 要求 instance_num=3、volume_type=HIGH、volume_size=200， 不满足时返回 CloudTable.0255； 其余节点按该字段选择存储介质，取值与规格查询接口返回的 volume_type 一致。 **取值范围**：大写字母串，云盘取值 COMMON、HIGH、NORMALHIGH、ULTRAHIGH、EXTREMEHIGH。 **默认取值**：不涉及。
	VolumeType *CreateClusterInstanceBodyVolumeType `json:"volume_type,omitempty"`

	// **参数解释**：单节点磁盘大小，单位 GB。 **约束限制**：必填，且必须为 100 的整数倍。 创建时按引擎与节点类型校验上下限：Doris 与 StarRocks 的 FE 为 200-2000， Doris 的 BE 与 StarRocks 的 BE 均为 400 至账号配额上限，ClickHouse 的 server 不小于 500 且不超过账号配额上限， ClickHouse 的 zookeeper 不超过 1000，HBase 的 regionserver 不超过 30000； 超出范围时创建失败。 **取值范围**：1-30000，实际取值受上述引擎与节点类型约束。 **默认取值**：不涉及。
	VolumeSize int32 `json:"volume_size"`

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
