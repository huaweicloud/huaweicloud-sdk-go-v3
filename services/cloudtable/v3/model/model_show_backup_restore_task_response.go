package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ShowBackupRestoreTaskResponse Response Object
type ShowBackupRestoreTaskResponse struct {

	// **参数解释**：备份或恢复任务ID。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
	TaskId string `json:"task_id"`

	// **参数解释**：任务类型。 **约束限制**：不涉及。 **取值范围**：BACKUP（备份）、RESTORE（恢复）。 **默认取值**：不涉及。
	TaskType ShowBackupRestoreTaskResponseTaskType `json:"task_type"`

	// **参数解释**：任务状态。 **约束限制**：不涉及。 **取值范围**：RUNNING（执行中）、FAILED（失败）、STOPPED（已取消）、SUCCESS（成功）。 **默认取值**：提交任务时写入 RUNNING。
	TaskStatus ShowBackupRestoreTaskResponseTaskStatus `json:"task_status"`

	// **参数解释**：任务进度。 **约束限制**：不涉及。 **取值范围**：0%-100% 形式的百分比字符串。 **默认取值**：不涉及。
	TaskProgress *string `json:"task_progress,omitempty"`

	// **参数解释**：目标集群ID。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
	TargetClusterId *string `json:"target_cluster_id,omitempty"`

	// **参数解释**：目标集群名称。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
	TargetClusterName *string `json:"target_cluster_name,omitempty"`

	// **参数解释**：备份ID。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
	BackupId *string `json:"backup_id,omitempty"`

	// **参数解释**：备份名称。 **约束限制**：不涉及。 **取值范围**：长度 1-128 个字符。 **默认取值**：不涉及。
	BackupName *string `json:"backup_name,omitempty"`

	// **参数解释**：备份任务ID。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
	BackupJobId *string `json:"backup_job_id,omitempty"`

	// **参数解释**：任务失败原因。 **约束限制**：不涉及。 **取值范围**：长度 1-255 个字符。 **默认取值**：不涉及。
	ErrorMsg *string `json:"error_msg,omitempty"`

	// **参数解释**：任务开始时间。 **约束限制**：不涉及。 **取值范围**：符合 date-time 格式的 UTC 时间。 **默认取值**：不涉及。
	StartTime string `json:"start_time"`

	// **参数解释**：任务结束时间。 **约束限制**：不涉及。 **取值范围**：符合 date-time 格式的 UTC 时间。 **默认取值**：不涉及，任务未结束时不返回。
	EndTime *string `json:"end_time,omitempty"`

	// **参数解释**：任务携带的库表映射元数据。 **约束限制**：不涉及。 **取值范围**：数组元素个数 0-1024。 **默认取值**：不涉及，metadata 为空时返回空数组。
	Metadata *[]BackupDatabaseMapping `json:"metadata,omitempty"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ShowBackupRestoreTaskResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowBackupRestoreTaskResponse struct{}"
	}

	return strings.Join([]string{"ShowBackupRestoreTaskResponse", string(data)}, " ")
}

type ShowBackupRestoreTaskResponseTaskType struct {
	value string
}

type ShowBackupRestoreTaskResponseTaskTypeEnum struct {
	BACKUP  ShowBackupRestoreTaskResponseTaskType
	RESTORE ShowBackupRestoreTaskResponseTaskType
}

func GetShowBackupRestoreTaskResponseTaskTypeEnum() ShowBackupRestoreTaskResponseTaskTypeEnum {
	return ShowBackupRestoreTaskResponseTaskTypeEnum{
		BACKUP: ShowBackupRestoreTaskResponseTaskType{
			value: "BACKUP",
		},
		RESTORE: ShowBackupRestoreTaskResponseTaskType{
			value: "RESTORE",
		},
	}
}

func (c ShowBackupRestoreTaskResponseTaskType) Value() string {
	return c.value
}

func (c ShowBackupRestoreTaskResponseTaskType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowBackupRestoreTaskResponseTaskType) UnmarshalJSON(b []byte) error {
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

type ShowBackupRestoreTaskResponseTaskStatus struct {
	value string
}

type ShowBackupRestoreTaskResponseTaskStatusEnum struct {
	RUNNING ShowBackupRestoreTaskResponseTaskStatus
	FAILED  ShowBackupRestoreTaskResponseTaskStatus
	STOPPED ShowBackupRestoreTaskResponseTaskStatus
	SUCCESS ShowBackupRestoreTaskResponseTaskStatus
}

func GetShowBackupRestoreTaskResponseTaskStatusEnum() ShowBackupRestoreTaskResponseTaskStatusEnum {
	return ShowBackupRestoreTaskResponseTaskStatusEnum{
		RUNNING: ShowBackupRestoreTaskResponseTaskStatus{
			value: "RUNNING",
		},
		FAILED: ShowBackupRestoreTaskResponseTaskStatus{
			value: "FAILED",
		},
		STOPPED: ShowBackupRestoreTaskResponseTaskStatus{
			value: "STOPPED",
		},
		SUCCESS: ShowBackupRestoreTaskResponseTaskStatus{
			value: "SUCCESS",
		},
	}
}

func (c ShowBackupRestoreTaskResponseTaskStatus) Value() string {
	return c.value
}

func (c ShowBackupRestoreTaskResponseTaskStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowBackupRestoreTaskResponseTaskStatus) UnmarshalJSON(b []byte) error {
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
