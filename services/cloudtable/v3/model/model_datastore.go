package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// Datastore **参数解释**：集群内核引擎，具体请参见Datastore对象。 **约束限制**：不涉及 **取值范围**：不涉及 **默认取值**：不涉及
type Datastore struct {

	// **参数解释**：内核引擎版本号。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字、“.”、“_”和“-”组成，且长度为1-255个字符。 **默认取值**：不涉及
	Version string `json:"version"`

	// **参数解释**：集群数据库类型。 **约束限制**：不涉及 **取值范围**： - hbase：HBase引擎 - doris：Doris引擎 - clickhouse：ClickHouse引擎 - starrocks：StarRocks引擎  **默认取值**：不涉及
	Type DatastoreType `json:"type"`
}

func (o Datastore) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Datastore struct{}"
	}

	return strings.Join([]string{"Datastore", string(data)}, " ")
}

type DatastoreType struct {
	value string
}

type DatastoreTypeEnum struct {
	DORIS      DatastoreType
	HBASE      DatastoreType
	CLICKHOUSE DatastoreType
	STARROCKS  DatastoreType
}

func GetDatastoreTypeEnum() DatastoreTypeEnum {
	return DatastoreTypeEnum{
		DORIS: DatastoreType{
			value: "doris",
		},
		HBASE: DatastoreType{
			value: "hbase",
		},
		CLICKHOUSE: DatastoreType{
			value: "clickhouse",
		},
		STARROCKS: DatastoreType{
			value: "starrocks",
		},
	}
}

func (c DatastoreType) Value() string {
	return c.value
}

func (c DatastoreType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *DatastoreType) UnmarshalJSON(b []byte) error {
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
