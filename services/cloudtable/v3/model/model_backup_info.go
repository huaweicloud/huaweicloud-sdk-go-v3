package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// BackupInfo 备份信息
type BackupInfo struct {

	// **参数解释**：备份ID，取自查询备份列表接口返回的 backup_list[].backup_id。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
	BackupId string `json:"backup_id"`

	// **参数解释**：备份名称。 **约束限制**：不涉及。 **取值范围**：长度 1-128 个字符。 **默认取值**：不涉及。
	BackupName string `json:"backup_name"`

	// **参数解释**：备份描述。 **约束限制**：不涉及。 **取值范围**：长度 0-255 个字符。 **默认取值**：不涉及。
	Description *string `json:"description,omitempty"`

	// **参数解释**：备份状态。 **约束限制**：不涉及。 **取值范围**：BACKUPING（备份中）、AVAILABLE（已就绪）、UNAVAILABLE（不可用）。 **默认取值**：创建备份时写入 BACKUPING。
	BackupStatus BackupInfoBackupStatus `json:"backup_status"`

	// **参数解释**：备份占用大小，单位字节。 **约束限制**：不涉及。 **取值范围**：大于等于 0 的整数，由各备份对象大小累加得出。 **默认取值**：不涉及，非 AVAILABLE 状态不返回。
	BackupSize *int64 `json:"backup_size,omitempty"`

	// **参数解释**：备份创建时间。 **约束限制**：不涉及。 **取值范围**：符合 date-time 格式的 UTC 时间。 **默认取值**：不涉及。
	CreateTime string `json:"create_time"`

	// **参数解释**：备份完成时间。 **约束限制**：不涉及。 **取值范围**：符合 date-time 格式的 UTC 时间。 **默认取值**：不涉及，备份未完成时不返回该字段。
	EndTime *string `json:"end_time,omitempty"`

	// **参数解释**：备份来源。 **约束限制**：不涉及。 **取值范围**：AUTO、MANUAL。 **默认取值**：不涉及。
	BackupSource *BackupInfoBackupSource `json:"backup_source,omitempty"`

	// **参数解释**：关联的备份任务ID。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符。 **默认取值**：不涉及。
	TaskId *string `json:"task_id,omitempty"`
}

func (o BackupInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BackupInfo struct{}"
	}

	return strings.Join([]string{"BackupInfo", string(data)}, " ")
}

type BackupInfoBackupStatus struct {
	value string
}

type BackupInfoBackupStatusEnum struct {
	AVAILABLE   BackupInfoBackupStatus
	UNAVAILABLE BackupInfoBackupStatus
	BACKUPING   BackupInfoBackupStatus
}

func GetBackupInfoBackupStatusEnum() BackupInfoBackupStatusEnum {
	return BackupInfoBackupStatusEnum{
		AVAILABLE: BackupInfoBackupStatus{
			value: "AVAILABLE",
		},
		UNAVAILABLE: BackupInfoBackupStatus{
			value: "UNAVAILABLE",
		},
		BACKUPING: BackupInfoBackupStatus{
			value: "BACKUPING",
		},
	}
}

func (c BackupInfoBackupStatus) Value() string {
	return c.value
}

func (c BackupInfoBackupStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *BackupInfoBackupStatus) UnmarshalJSON(b []byte) error {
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

type BackupInfoBackupSource struct {
	value string
}

type BackupInfoBackupSourceEnum struct {
	AUTO   BackupInfoBackupSource
	MANUAL BackupInfoBackupSource
}

func GetBackupInfoBackupSourceEnum() BackupInfoBackupSourceEnum {
	return BackupInfoBackupSourceEnum{
		AUTO: BackupInfoBackupSource{
			value: "AUTO",
		},
		MANUAL: BackupInfoBackupSource{
			value: "MANUAL",
		},
	}
}

func (c BackupInfoBackupSource) Value() string {
	return c.value
}

func (c BackupInfoBackupSource) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *BackupInfoBackupSource) UnmarshalJSON(b []byte) error {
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
