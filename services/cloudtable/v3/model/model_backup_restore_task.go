package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// BackupRestoreTask **参数解释**：备份恢复任务信息 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type BackupRestoreTask struct {

	// **参数解释**：备份或恢复任务ID。 **取值范围**：由英文字母、数字以及“-”组成，且长度为1-64个字符。
	TaskId string `json:"task_id"`

	// **参数解释**：任务类型。 **取值范围**： - BACKUP：备份 - RESTORE：恢复
	TaskType BackupRestoreTaskTaskType `json:"task_type"`

	// **参数解释**：任务状态。 **取值范围**： - RUNNING：执行中 - FAILED：失败 - STOPPED：已取消 - SUCCESS：成功
	TaskStatus BackupRestoreTaskTaskStatus `json:"task_status"`

	// **参数解释**：任务进度。 **取值范围**：0%-100%形式的百分比字符串。
	TaskProgress *string `json:"task_progress,omitempty"`

	// **参数解释**：目标集群ID。 **取值范围**：由英文字母、数字以及“-”组成，且长度为1-64个字符。
	TargetClusterId *string `json:"target_cluster_id,omitempty"`

	// **参数解释**：目标集群名称。 **取值范围**：不涉及
	TargetClusterName *string `json:"target_cluster_name,omitempty"`

	// **参数解释**：备份ID。 **取值范围**：由英文字母、数字以及“-”组成，且长度为1-64个字符。
	BackupId *string `json:"backup_id,omitempty"`

	// **参数解释**：备份名称。 **取值范围**：不涉及
	BackupName *string `json:"backup_name,omitempty"`

	// **参数解释**：备份任务ID。 **取值范围**：由英文字母、数字以及“-”组成，且长度为1-64个字符。
	BackupJobId *string `json:"backup_job_id,omitempty"`

	// **参数解释**：任务失败原因。 **取值范围**：长度1-255个字符。
	ErrorMsg *string `json:"error_msg,omitempty"`

	// **参数解释**：任务开始时间。 **取值范围**：符合date-time格式的UTC时间。
	StartTime string `json:"start_time"`

	// **参数解释**：任务结束时间。 **取值范围**：符合date-time格式的UTC时间。
	EndTime *string `json:"end_time,omitempty"`
}

func (o BackupRestoreTask) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BackupRestoreTask struct{}"
	}

	return strings.Join([]string{"BackupRestoreTask", string(data)}, " ")
}

type BackupRestoreTaskTaskType struct {
	value string
}

type BackupRestoreTaskTaskTypeEnum struct {
	BACKUP  BackupRestoreTaskTaskType
	RESTORE BackupRestoreTaskTaskType
}

func GetBackupRestoreTaskTaskTypeEnum() BackupRestoreTaskTaskTypeEnum {
	return BackupRestoreTaskTaskTypeEnum{
		BACKUP: BackupRestoreTaskTaskType{
			value: "BACKUP",
		},
		RESTORE: BackupRestoreTaskTaskType{
			value: "RESTORE",
		},
	}
}

func (c BackupRestoreTaskTaskType) Value() string {
	return c.value
}

func (c BackupRestoreTaskTaskType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *BackupRestoreTaskTaskType) UnmarshalJSON(b []byte) error {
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

type BackupRestoreTaskTaskStatus struct {
	value string
}

type BackupRestoreTaskTaskStatusEnum struct {
	RUNNING BackupRestoreTaskTaskStatus
	FAILED  BackupRestoreTaskTaskStatus
	STOPPED BackupRestoreTaskTaskStatus
	SUCCESS BackupRestoreTaskTaskStatus
}

func GetBackupRestoreTaskTaskStatusEnum() BackupRestoreTaskTaskStatusEnum {
	return BackupRestoreTaskTaskStatusEnum{
		RUNNING: BackupRestoreTaskTaskStatus{
			value: "RUNNING",
		},
		FAILED: BackupRestoreTaskTaskStatus{
			value: "FAILED",
		},
		STOPPED: BackupRestoreTaskTaskStatus{
			value: "STOPPED",
		},
		SUCCESS: BackupRestoreTaskTaskStatus{
			value: "SUCCESS",
		},
	}
}

func (c BackupRestoreTaskTaskStatus) Value() string {
	return c.value
}

func (c BackupRestoreTaskTaskStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *BackupRestoreTaskTaskStatus) UnmarshalJSON(b []byte) error {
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
