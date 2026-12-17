package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ShowBackupJobResponse Response Object
type ShowBackupJobResponse struct {

	// **参数解释**：任务ID。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
	JobId string `json:"job_id"`

	// **参数解释**：任务类型。 **约束限制**：不涉及。 **取值范围**：SCHEDULED（定时任务）、ONE_TIME（一次性任务）。 **默认取值**：不涉及。
	Type ShowBackupJobResponseType `json:"type"`

	// **参数解释**：任务名称。 **约束限制**：不涉及。 **取值范围**：长度 1-128 个字符。 **默认取值**：不涉及。
	JobName string `json:"job_name"`

	// **参数解释**：备份范围，由 database_objects 的形态推导。 **约束限制**：不涉及。 **取值范围**：CLUSTER、DATABASE、TABLES。 **默认取值**：不涉及，按 database_objects 自动推导。
	BackupScope *ShowBackupJobResponseBackupScope `json:"backup_scope,omitempty"`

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

	// **参数解释**：任务配置的数据库对象列表。 **约束限制**：不涉及。 **取值范围**：数组元素个数 0-2000。 **默认取值**：不涉及。
	DatabaseObjects *[]BackupDatabaseObject `json:"database_objects,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ShowBackupJobResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowBackupJobResponse struct{}"
	}

	return strings.Join([]string{"ShowBackupJobResponse", string(data)}, " ")
}

type ShowBackupJobResponseType struct {
	value string
}

type ShowBackupJobResponseTypeEnum struct {
	SCHEDULED ShowBackupJobResponseType
	ONE_TIME  ShowBackupJobResponseType
}

func GetShowBackupJobResponseTypeEnum() ShowBackupJobResponseTypeEnum {
	return ShowBackupJobResponseTypeEnum{
		SCHEDULED: ShowBackupJobResponseType{
			value: "SCHEDULED",
		},
		ONE_TIME: ShowBackupJobResponseType{
			value: "ONE_TIME",
		},
	}
}

func (c ShowBackupJobResponseType) Value() string {
	return c.value
}

func (c ShowBackupJobResponseType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowBackupJobResponseType) UnmarshalJSON(b []byte) error {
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

type ShowBackupJobResponseBackupScope struct {
	value string
}

type ShowBackupJobResponseBackupScopeEnum struct {
	CLUSTER  ShowBackupJobResponseBackupScope
	DATABASE ShowBackupJobResponseBackupScope
	TABLES   ShowBackupJobResponseBackupScope
}

func GetShowBackupJobResponseBackupScopeEnum() ShowBackupJobResponseBackupScopeEnum {
	return ShowBackupJobResponseBackupScopeEnum{
		CLUSTER: ShowBackupJobResponseBackupScope{
			value: "CLUSTER",
		},
		DATABASE: ShowBackupJobResponseBackupScope{
			value: "DATABASE",
		},
		TABLES: ShowBackupJobResponseBackupScope{
			value: "TABLES",
		},
	}
}

func (c ShowBackupJobResponseBackupScope) Value() string {
	return c.value
}

func (c ShowBackupJobResponseBackupScope) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowBackupJobResponseBackupScope) UnmarshalJSON(b []byte) error {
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
