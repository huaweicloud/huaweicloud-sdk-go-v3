package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListBackupRestoreTasksRequest Request Object
type ListBackupRestoreTasksRequest struct {

	// **参数解释**：集群ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.html)。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	ClusterId string `json:"cluster_id"`

	// **参数解释**：语言类型。 **约束限制**：不涉及 **取值范围**： - zh-cn：中文 - en-us：英文  **默认取值**：en-us。
	XLanguage *ListBackupRestoreTasksRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及 **取值范围**：application/json。 **默认取值**：不涉及
	ContentType ListBackupRestoreTasksRequestContentType `json:"Content-Type"`

	// **参数解释**：每页返回的数据条数，用于分页控制。 **约束限制**：不涉及 **取值范围**：1到100之间（含1和100）的整数。 **默认取值**：10。
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**：分页偏移量，从0开始。 **约束限制**：不涉及 **取值范围**：大于等于0。 **默认取值**：0。
	Offset *int32 `json:"offset,omitempty"`

	// **参数解释**：任务类型筛选，不传表示查询所有类型。 **约束限制**：不涉及 **取值范围**： - BACKUP：备份任务 - RESTORE：恢复任务  **默认取值**：不涉及
	TaskType *string `json:"task_type,omitempty"`

	// **参数解释**：任务ID筛选。 **约束限制**：不涉及 **取值范围**：由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	TaskId *string `json:"task_id,omitempty"`

	// **参数解释**：排序字段。 **约束限制**：不涉及 **取值范围**： - start_time：开始时间 - end_time：结束时间  **默认取值**：start_time
	SortKey *ListBackupRestoreTasksRequestSortKey `json:"sort_key,omitempty"`

	// **参数解释**：排序方向。 **约束限制**：不涉及 **取值范围**： - asc：升序 - desc：降序  **默认取值**：desc。
	SortDir *ListBackupRestoreTasksRequestSortDir `json:"sort_dir,omitempty"`
}

func (o ListBackupRestoreTasksRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListBackupRestoreTasksRequest struct{}"
	}

	return strings.Join([]string{"ListBackupRestoreTasksRequest", string(data)}, " ")
}

type ListBackupRestoreTasksRequestXLanguage struct {
	value string
}

type ListBackupRestoreTasksRequestXLanguageEnum struct {
	ZH_CN ListBackupRestoreTasksRequestXLanguage
	EN_US ListBackupRestoreTasksRequestXLanguage
}

func GetListBackupRestoreTasksRequestXLanguageEnum() ListBackupRestoreTasksRequestXLanguageEnum {
	return ListBackupRestoreTasksRequestXLanguageEnum{
		ZH_CN: ListBackupRestoreTasksRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: ListBackupRestoreTasksRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c ListBackupRestoreTasksRequestXLanguage) Value() string {
	return c.value
}

func (c ListBackupRestoreTasksRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListBackupRestoreTasksRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type ListBackupRestoreTasksRequestContentType struct {
	value string
}

type ListBackupRestoreTasksRequestContentTypeEnum struct {
	APPLICATION_JSON ListBackupRestoreTasksRequestContentType
}

func GetListBackupRestoreTasksRequestContentTypeEnum() ListBackupRestoreTasksRequestContentTypeEnum {
	return ListBackupRestoreTasksRequestContentTypeEnum{
		APPLICATION_JSON: ListBackupRestoreTasksRequestContentType{
			value: "application/json",
		},
	}
}

func (c ListBackupRestoreTasksRequestContentType) Value() string {
	return c.value
}

func (c ListBackupRestoreTasksRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListBackupRestoreTasksRequestContentType) UnmarshalJSON(b []byte) error {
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

type ListBackupRestoreTasksRequestSortKey struct {
	value string
}

type ListBackupRestoreTasksRequestSortKeyEnum struct {
	START_TIME ListBackupRestoreTasksRequestSortKey
	END_TIME   ListBackupRestoreTasksRequestSortKey
}

func GetListBackupRestoreTasksRequestSortKeyEnum() ListBackupRestoreTasksRequestSortKeyEnum {
	return ListBackupRestoreTasksRequestSortKeyEnum{
		START_TIME: ListBackupRestoreTasksRequestSortKey{
			value: "start_time",
		},
		END_TIME: ListBackupRestoreTasksRequestSortKey{
			value: "end_time",
		},
	}
}

func (c ListBackupRestoreTasksRequestSortKey) Value() string {
	return c.value
}

func (c ListBackupRestoreTasksRequestSortKey) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListBackupRestoreTasksRequestSortKey) UnmarshalJSON(b []byte) error {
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

type ListBackupRestoreTasksRequestSortDir struct {
	value string
}

type ListBackupRestoreTasksRequestSortDirEnum struct {
	ASC  ListBackupRestoreTasksRequestSortDir
	DESC ListBackupRestoreTasksRequestSortDir
}

func GetListBackupRestoreTasksRequestSortDirEnum() ListBackupRestoreTasksRequestSortDirEnum {
	return ListBackupRestoreTasksRequestSortDirEnum{
		ASC: ListBackupRestoreTasksRequestSortDir{
			value: "asc",
		},
		DESC: ListBackupRestoreTasksRequestSortDir{
			value: "desc",
		},
	}
}

func (c ListBackupRestoreTasksRequestSortDir) Value() string {
	return c.value
}

func (c ListBackupRestoreTasksRequestSortDir) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListBackupRestoreTasksRequestSortDir) UnmarshalJSON(b []byte) error {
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
