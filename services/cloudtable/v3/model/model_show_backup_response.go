package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ShowBackupResponse Response Object
type ShowBackupResponse struct {

	// **参数解释**：备份ID。 **取值范围**：由英文字母、数字及“-”组成，且长度为1-64个字符。
	BackupId string `json:"backup_id"`

	// **参数解释**：备份名称。 **取值范围**：不涉及
	BackupName string `json:"backup_name"`

	// **参数解释**：备份描述。 **取值范围**：长度0-255个字符。
	Description *string `json:"description,omitempty"`

	// **参数解释**：备份状态。 **取值范围**： - BACKUPING：备份中 - AVAILABLE：已就绪 - UNAVAILABLE：不可用
	BackupStatus ShowBackupResponseBackupStatus `json:"backup_status"`

	// **参数解释**：备份占用大小，单位字节。 **取值范围**：大于等于0的整数，由各备份对象大小累加得出。
	BackupSize *int64 `json:"backup_size,omitempty"`

	// **参数解释**：备份创建时间。 **取值范围**：符合date-time格式的UTC时间。
	CreateTime string `json:"create_time"`

	// **参数解释**：备份完成时间。 **取值范围**：符合date-time格式的UTC时间。
	EndTime *string `json:"end_time,omitempty"`

	// **参数解释**：备份来源。 **取值范围**： - AUTO：自动备份 - MANUAL：手动备份
	BackupSource *ShowBackupResponseBackupSource `json:"backup_source,omitempty"`

	// **参数解释**：关联的备份任务ID。 **取值范围**：由英文字母、数字及“-”组成，且长度为1-64个字符。
	TaskId *string `json:"task_id,omitempty"`

	// **参数解释**：备份包含的数据库对象列表。 **取值范围**：不涉及
	DatabaseObjects []BackupDatabaseObject `json:"database_objects"`

	XRequestId     *string `json:"X-Request-Id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ShowBackupResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowBackupResponse struct{}"
	}

	return strings.Join([]string{"ShowBackupResponse", string(data)}, " ")
}

type ShowBackupResponseBackupStatus struct {
	value string
}

type ShowBackupResponseBackupStatusEnum struct {
	AVAILABLE   ShowBackupResponseBackupStatus
	UNAVAILABLE ShowBackupResponseBackupStatus
	BACKUPING   ShowBackupResponseBackupStatus
}

func GetShowBackupResponseBackupStatusEnum() ShowBackupResponseBackupStatusEnum {
	return ShowBackupResponseBackupStatusEnum{
		AVAILABLE: ShowBackupResponseBackupStatus{
			value: "AVAILABLE",
		},
		UNAVAILABLE: ShowBackupResponseBackupStatus{
			value: "UNAVAILABLE",
		},
		BACKUPING: ShowBackupResponseBackupStatus{
			value: "BACKUPING",
		},
	}
}

func (c ShowBackupResponseBackupStatus) Value() string {
	return c.value
}

func (c ShowBackupResponseBackupStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowBackupResponseBackupStatus) UnmarshalJSON(b []byte) error {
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

type ShowBackupResponseBackupSource struct {
	value string
}

type ShowBackupResponseBackupSourceEnum struct {
	AUTO   ShowBackupResponseBackupSource
	MANUAL ShowBackupResponseBackupSource
}

func GetShowBackupResponseBackupSourceEnum() ShowBackupResponseBackupSourceEnum {
	return ShowBackupResponseBackupSourceEnum{
		AUTO: ShowBackupResponseBackupSource{
			value: "AUTO",
		},
		MANUAL: ShowBackupResponseBackupSource{
			value: "MANUAL",
		},
	}
}

func (c ShowBackupResponseBackupSource) Value() string {
	return c.value
}

func (c ShowBackupResponseBackupSource) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowBackupResponseBackupSource) UnmarshalJSON(b []byte) error {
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
