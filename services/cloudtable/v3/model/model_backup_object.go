package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// BackupObject **参数解释**：备份对象。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type BackupObject struct {

	// **参数解释**：备份对象类型。 **约束限制**：不涉及 **取值范围**：TABLE：表级备份对象。 **默认取值**：不涉及
	ObjectType BackupObjectObjectType `json:"object_type"`

	// **参数解释**：备份对象名称，即表名。 **约束限制**：须为集群中实际存在的表名。 **取值范围**：长度为1-1024个字符，不得包含空字符与反引号。 **默认取值**：不涉及
	ObjectName string `json:"object_name"`
}

func (o BackupObject) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BackupObject struct{}"
	}

	return strings.Join([]string{"BackupObject", string(data)}, " ")
}

type BackupObjectObjectType struct {
	value string
}

type BackupObjectObjectTypeEnum struct {
	TABLE BackupObjectObjectType
}

func GetBackupObjectObjectTypeEnum() BackupObjectObjectTypeEnum {
	return BackupObjectObjectTypeEnum{
		TABLE: BackupObjectObjectType{
			value: "TABLE",
		},
	}
}

func (c BackupObjectObjectType) Value() string {
	return c.value
}

func (c BackupObjectObjectType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *BackupObjectObjectType) UnmarshalJSON(b []byte) error {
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
