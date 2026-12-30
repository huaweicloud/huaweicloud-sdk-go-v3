package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ShowBackupJobResponse Response Object
type ShowBackupJobResponse struct {

	// **参数解释**：任务ID。 **取值范围**：由英文字母、数字以及“-”组成，且长度为1-64个字符。
	JobId string `json:"job_id"`

	// **参数解释**：任务类型。 **取值范围**： - SCHEDULED：定时任务 - ONE_TIME：即时任务
	Type ShowBackupJobResponseType `json:"type"`

	// **参数解释**：任务名称。 **取值范围**：不涉及
	JobName string `json:"job_name"`

	// **参数解释**：备份范围，由database_objects的形态推导。 **取值范围**： - CLUSTER：备份整个集群 - DATABASE：备份指定数据库 - TABLES：备份指定的库表
	BackupScope *ShowBackupJobResponseBackupScope `json:"backup_scope,omitempty"`

	// **参数解释**：首次执行时间。 **取值范围**：符合date-time格式的UTC时间，入参按yyyy-MM-dd'T'HH:mm:ss'Z'解析。
	StartTime *string `json:"start_time,omitempty"`

	// **参数解释**：执行间隔天数。 **取值范围**：1-999。
	IntervalDays *int32 `json:"interval_days,omitempty"`

	// **参数解释**：已备份数量。 **取值范围**：大于等于0的整数。
	BackupCount *int32 `json:"backup_count,omitempty"`

	// **参数解释**：保留数量，仅对该任务生成的备份生效。 **取值范围**：1-100。
	RetentionCount *int32 `json:"retention_count,omitempty"`

	// **参数解释**：任务描述。 **取值范围**：长度为0-255个字符。
	Description *string `json:"description,omitempty"`

	// **参数解释**：任务启用状态。 **取值范围**： - true：任务已启动 - false：任务未启动
	IsEnabled bool `json:"is_enabled"`

	// **参数解释**：创建时间。 **取值范围**：符合date-time格式的UTC时间。
	CreateTime string `json:"create_time"`

	// **参数解释**：更新时间。 **取值范围**：符合date-time格式的UTC时间。
	UpdateTime string `json:"update_time"`

	// **参数解释**：最近一次执行失败的原因。 **取值范围**：长度为1-255个字符。
	ErrorMsg *string `json:"error_msg,omitempty"`

	// **参数解释**：最近执行的任务ID。 **取值范围**：由英文字母、数字以及“-”组成，且长度为1-64个字符。
	LastTaskId *string `json:"last_task_id,omitempty"`

	// **参数解释**：上次执行时间。 **取值范围**：符合date-time格式的UTC时间。
	LastExecuteTime *string `json:"last_execute_time,omitempty"`

	// **参数解释**：下次执行时间。 **取值范围**：符合date-time格式的UTC时间。
	NextExecuteTime *string `json:"next_execute_time,omitempty"`

	// **参数解释**：任务配置的数据库对象列表。 **取值范围**：不涉及。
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
