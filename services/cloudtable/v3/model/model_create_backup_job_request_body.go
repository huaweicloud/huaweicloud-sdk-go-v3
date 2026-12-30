package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// CreateBackupJobRequestBody **参数解释**：创建备份任务请求 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type CreateBackupJobRequestBody struct {

	// **参数解释**：任务类型。 **约束限制**：当任务类型为周期性备份时，start_time、interval_days、retention_count必填 **取值范围**： - SCHEDULED：按start_time、interval_days周期性备份 - ONE_TIME：提交后立即执行一次备份  **默认取值**：不涉及
	Type CreateBackupJobRequestBodyType `json:"type"`

	// **参数解释**：任务名称。 **约束限制**：不涉及 **取值范围**：只能由中文、英文字母、数字、“_”、“-”和“.”组成，且长度为1-128个字符。 **默认取值**：不涉及
	JobName string `json:"job_name"`

	// **参数解释**：要备份的数据库与对象列表。 **约束限制**：不传表示集群级备份；只列库不带对象表示库级备份；带对象表示表级备份。 **取值范围**：数组元素个数0-2000。 **默认取值**：不涉及，缺省按集群级备份。
	DatabaseObjects *[]BackupDatabaseObject `json:"database_objects,omitempty"`

	// **参数解释**：备份任务的首次执行时间，精确到秒。 **约束限制**：任务类型为SCHEDULED时必填。任务类型为ONE_TIME时可省略。 **取值范围**：格式为yyyy-MM-ddTHH:mm:ss。可带时区后缀Z或±HH:mm，建议带时区，例如2026-11-19T10:00:00+08:00等于北京时间10点。不带时区时按UTC解释，例如2026-11-19T02:00:00等于北京时间2026-11-19T10:00:00。 **默认取值**：不涉及
	StartTime *string `json:"start_time,omitempty"`

	// **参数解释**：执行间隔天数。 **约束限制**：任务类型为SCHEDULED时必填，且必须大于0。 **取值范围**：1-999。 **默认取值**：不涉及
	IntervalDays *int32 `json:"interval_days,omitempty"`

	// **参数解释**：备份保留数量。 **约束限制**：任务类型为SCHEDULED时必填，仅对该任务生成的备份生效。 **取值范围**：1-100。 **默认取值**：不涉及
	RetentionCount *int32 `json:"retention_count,omitempty"`

	// **参数解释**：任务是否启用。 **约束限制**：更新时不传则保留原值。 **取值范围**： - true：按计划执行 - false：暂停执行  **默认取值**：不涉及
	IsEnabled *bool `json:"is_enabled,omitempty"`

	// **参数解释**：任务描述。 **约束限制**：不涉及 **取值范围**：长度0-255个字符。 **默认取值**：不涉及
	Description *string `json:"description,omitempty"`
}

func (o CreateBackupJobRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateBackupJobRequestBody struct{}"
	}

	return strings.Join([]string{"CreateBackupJobRequestBody", string(data)}, " ")
}

type CreateBackupJobRequestBodyType struct {
	value string
}

type CreateBackupJobRequestBodyTypeEnum struct {
	SCHEDULED CreateBackupJobRequestBodyType
	ONE_TIME  CreateBackupJobRequestBodyType
}

func GetCreateBackupJobRequestBodyTypeEnum() CreateBackupJobRequestBodyTypeEnum {
	return CreateBackupJobRequestBodyTypeEnum{
		SCHEDULED: CreateBackupJobRequestBodyType{
			value: "SCHEDULED",
		},
		ONE_TIME: CreateBackupJobRequestBodyType{
			value: "ONE_TIME",
		},
	}
}

func (c CreateBackupJobRequestBodyType) Value() string {
	return c.value
}

func (c CreateBackupJobRequestBodyType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CreateBackupJobRequestBodyType) UnmarshalJSON(b []byte) error {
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
