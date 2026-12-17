package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// BackupJob 备份任务信息
type BackupJob struct {

	// **参数解释**：任务ID。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
	JobId string `json:"job_id"`

	// **参数解释**：任务类型。 **约束限制**：不涉及。 **取值范围**：SCHEDULED（定时任务）、ONE_TIME（一次性任务）。 **默认取值**：不涉及。
	Type BackupJobType `json:"type"`

	// **参数解释**：任务名称。 **约束限制**：不涉及。 **取值范围**：长度 1-128 个字符。 **默认取值**：不涉及。
	JobName string `json:"job_name"`

	// **参数解释**：备份范围，由 database_objects 的形态推导。 **约束限制**：不涉及。 **取值范围**：CLUSTER、DATABASE、TABLES。 **默认取值**：不涉及，按 database_objects 自动推导。
	BackupScope *BackupJobBackupScope `json:"backup_scope,omitempty"`

	// **参数解释**：首次执行时间。 **约束限制**：不涉及。 **取值范围**：符合 date-time 格式的 UTC 时间，入参按 yyyy-MM-dd'T'HH:mm:ss'Z' 解析。 **默认取值**：不涉及。
	StartTime *string `json:"start_time,omitempty"`

	// **参数解释**：执行间隔天数。 **约束限制**：不涉及。 **取值范围**：1-999。 **默认取值**：不涉及。
	IntervalDays *int32 `json:"interval_days,omitempty"`

	// **参数解释**：已备份数量。 **约束限制**：不涉及。 **取值范围**：大于等于 0 的整数。 **默认取值**：不涉及。
	BackupCount *int32 `json:"backup_count,omitempty"`

	// **参数解释**：保留数量，仅对该任务生成的备份生效。 **约束限制**：不涉及。 **取值范围**：1-100。 **默认取值**：不涉及。
	RetentionCount *int32 `json:"retention_count,omitempty"`

	// **参数解释**：任务描述。 **约束限制**：不涉及。 **取值范围**：长度 0-255 个字符。 **默认取值**：不涉及。
	Description *string `json:"description,omitempty"`

	// **参数解释**：任务启用状态。 **约束限制**：不涉及。 **取值范围**：true、false。 **默认取值**：不涉及。
	IsEnabled bool `json:"is_enabled"`

	// **参数解释**：创建时间。 **约束限制**：不涉及。 **取值范围**：符合 date-time 格式的 UTC 时间。 **默认取值**：不涉及。
	CreateTime string `json:"create_time"`

	// **参数解释**：更新时间。 **约束限制**：不涉及。 **取值范围**：符合 date-time 格式的 UTC 时间。 **默认取值**：不涉及。
	UpdateTime string `json:"update_time"`

	// **参数解释**：最近一次执行失败的原因。 **约束限制**：不涉及。 **取值范围**：长度 1-255 个字符。 **默认取值**：不涉及。
	ErrorMsg *string `json:"error_msg,omitempty"`

	// **参数解释**：最近执行的任务ID。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及，任务尚未执行时不返回。
	LastTaskId *string `json:"last_task_id,omitempty"`

	// **参数解释**：上次执行时间。 **约束限制**：不涉及。 **取值范围**：符合 date-time 格式的 UTC 时间。 **默认取值**：不涉及。
	LastExecuteTime *string `json:"last_execute_time,omitempty"`

	// **参数解释**：下次执行时间。 **约束限制**：不涉及。 **取值范围**：符合 date-time 格式的 UTC 时间。 **默认取值**：不涉及。
	NextExecuteTime *string `json:"next_execute_time,omitempty"`
}

func (o BackupJob) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BackupJob struct{}"
	}

	return strings.Join([]string{"BackupJob", string(data)}, " ")
}

type BackupJobType struct {
	value string
}

type BackupJobTypeEnum struct {
	SCHEDULED BackupJobType
	ONE_TIME  BackupJobType
}

func GetBackupJobTypeEnum() BackupJobTypeEnum {
	return BackupJobTypeEnum{
		SCHEDULED: BackupJobType{
			value: "SCHEDULED",
		},
		ONE_TIME: BackupJobType{
			value: "ONE_TIME",
		},
	}
}

func (c BackupJobType) Value() string {
	return c.value
}

func (c BackupJobType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *BackupJobType) UnmarshalJSON(b []byte) error {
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

type BackupJobBackupScope struct {
	value string
}

type BackupJobBackupScopeEnum struct {
	CLUSTER  BackupJobBackupScope
	DATABASE BackupJobBackupScope
	TABLES   BackupJobBackupScope
}

func GetBackupJobBackupScopeEnum() BackupJobBackupScopeEnum {
	return BackupJobBackupScopeEnum{
		CLUSTER: BackupJobBackupScope{
			value: "CLUSTER",
		},
		DATABASE: BackupJobBackupScope{
			value: "DATABASE",
		},
		TABLES: BackupJobBackupScope{
			value: "TABLES",
		},
	}
}

func (c BackupJobBackupScope) Value() string {
	return c.value
}

func (c BackupJobBackupScope) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *BackupJobBackupScope) UnmarshalJSON(b []byte) error {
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
