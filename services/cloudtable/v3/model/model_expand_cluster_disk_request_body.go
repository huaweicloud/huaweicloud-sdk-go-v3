package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ExpandClusterDiskRequestBody **参数解释**：磁盘容量扩容请求体。instance_type 与 disk_size 必填；不支持 disk_num。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type ExpandClusterDiskRequestBody struct {

	// **参数解释**：扩容磁盘的节点类型。 **约束限制**：HBase集群仅regionserver支持磁盘容量扩容，hmaster不支持。 **取值范围**： - frontend：Doris与StarRocks的FE节点 - backend：Doris与StarRocks的BE节点 - regionserver：HBase的RegionServer节点 - server：ClickHouse的Server节点 - zookeeper：ClickHouse的ZooKeeper节点  **默认取值**：不涉及
	InstanceType ExpandClusterDiskRequestBodyInstanceType `json:"instance_type"`

	// **参数解释**：扩容后的单盘容量，单位GB。 **约束限制**：必须大于当前单盘容量，且必须为100的整数倍（已开启增加磁盘能力的集群为10的整数倍）。 **取值范围**：1-30000，实际取值受上述引擎与节点类型约束。上限按节点类型区分：frontend不超过2000GB。ClickHouse的zookeeper不超过1000GB。HBase的regionserver不超过30000GB。Doris的backend、StarRocks的backend、ClickHouse的server不超过账号对应的配额上限。 **默认取值**：不涉及
	DiskSize int32 `json:"disk_size"`
}

func (o ExpandClusterDiskRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ExpandClusterDiskRequestBody struct{}"
	}

	return strings.Join([]string{"ExpandClusterDiskRequestBody", string(data)}, " ")
}

type ExpandClusterDiskRequestBodyInstanceType struct {
	value string
}

type ExpandClusterDiskRequestBodyInstanceTypeEnum struct {
	FRONTEND     ExpandClusterDiskRequestBodyInstanceType
	BACKEND      ExpandClusterDiskRequestBodyInstanceType
	REGIONSERVER ExpandClusterDiskRequestBodyInstanceType
	SERVER       ExpandClusterDiskRequestBodyInstanceType
	ZOOKEEPER    ExpandClusterDiskRequestBodyInstanceType
}

func GetExpandClusterDiskRequestBodyInstanceTypeEnum() ExpandClusterDiskRequestBodyInstanceTypeEnum {
	return ExpandClusterDiskRequestBodyInstanceTypeEnum{
		FRONTEND: ExpandClusterDiskRequestBodyInstanceType{
			value: "frontend",
		},
		BACKEND: ExpandClusterDiskRequestBodyInstanceType{
			value: "backend",
		},
		REGIONSERVER: ExpandClusterDiskRequestBodyInstanceType{
			value: "regionserver",
		},
		SERVER: ExpandClusterDiskRequestBodyInstanceType{
			value: "server",
		},
		ZOOKEEPER: ExpandClusterDiskRequestBodyInstanceType{
			value: "zookeeper",
		},
	}
}

func (c ExpandClusterDiskRequestBodyInstanceType) Value() string {
	return c.value
}

func (c ExpandClusterDiskRequestBodyInstanceType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ExpandClusterDiskRequestBodyInstanceType) UnmarshalJSON(b []byte) error {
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
