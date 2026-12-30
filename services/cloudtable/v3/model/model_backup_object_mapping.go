package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// BackupObjectMapping **参数解释**：表映射 - 用于描述源表到目标表的映射关系 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type BackupObjectMapping struct {

	// **参数解释**：对象类型。 **约束限制**：不涉及 **取值范围**：TABLE：表级映射 **默认取值**：不涉及
	ObjectType BackupObjectMappingObjectType `json:"object_type"`

	// **参数解释**：源表名，即备份中的原始名称。 **约束限制**：必须存在于来源数据库的备份对象集合中，否则返回参数错误。 **取值范围**：长度为1-1024个字符，不得包含空格字符与反引号。 **默认取值**：不涉及
	ObjectName string `json:"object_name"`

	// **参数解释**：恢复后的目标表名。 **约束限制**：为空时沿用源表名。非空时在目标数据库中建同名新表。 **取值范围**：长度为1-1024个字符，不得包含空字符与反引号。 **默认取值**：不涉及
	TargetName *string `json:"target_name,omitempty"`
}

func (o BackupObjectMapping) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BackupObjectMapping struct{}"
	}

	return strings.Join([]string{"BackupObjectMapping", string(data)}, " ")
}

type BackupObjectMappingObjectType struct {
	value string
}

type BackupObjectMappingObjectTypeEnum struct {
	TABLE BackupObjectMappingObjectType
}

func GetBackupObjectMappingObjectTypeEnum() BackupObjectMappingObjectTypeEnum {
	return BackupObjectMappingObjectTypeEnum{
		TABLE: BackupObjectMappingObjectType{
			value: "TABLE",
		},
	}
}

func (c BackupObjectMappingObjectType) Value() string {
	return c.value
}

func (c BackupObjectMappingObjectType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *BackupObjectMappingObjectType) UnmarshalJSON(b []byte) error {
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
