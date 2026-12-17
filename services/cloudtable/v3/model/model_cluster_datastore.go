package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ClusterDatastore **参数解释**：集群内核引擎信息。 **约束限制**：不涉及。 **取值范围**：对象，包含 type 与 version 两个字段。 **默认取值**：不涉及。
type ClusterDatastore struct {

	// **参数解释**：引擎类型。 **约束限制**：不涉及。 **取值范围**：hbase、doris、starrocks、clickhouse。 **默认取值**：不涉及。
	Type ClusterDatastoreType `json:"type"`

	// **参数解释**：引擎版本。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符的版本号。 **默认取值**：不涉及。
	Version *string `json:"version,omitempty"`
}

func (o ClusterDatastore) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ClusterDatastore struct{}"
	}

	return strings.Join([]string{"ClusterDatastore", string(data)}, " ")
}

type ClusterDatastoreType struct {
	value string
}

type ClusterDatastoreTypeEnum struct {
	HBASE      ClusterDatastoreType
	DORIS      ClusterDatastoreType
	STARROCKS  ClusterDatastoreType
	CLICKHOUSE ClusterDatastoreType
}

func GetClusterDatastoreTypeEnum() ClusterDatastoreTypeEnum {
	return ClusterDatastoreTypeEnum{
		HBASE: ClusterDatastoreType{
			value: "hbase",
		},
		DORIS: ClusterDatastoreType{
			value: "doris",
		},
		STARROCKS: ClusterDatastoreType{
			value: "starrocks",
		},
		CLICKHOUSE: ClusterDatastoreType{
			value: "clickhouse",
		},
	}
}

func (c ClusterDatastoreType) Value() string {
	return c.value
}

func (c ClusterDatastoreType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ClusterDatastoreType) UnmarshalJSON(b []byte) error {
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
