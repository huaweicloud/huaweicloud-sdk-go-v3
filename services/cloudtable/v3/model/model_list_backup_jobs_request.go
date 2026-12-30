package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListBackupJobsRequest Request Object
type ListBackupJobsRequest struct {

	// **参数解释**：集群ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.html)。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	ClusterId string `json:"cluster_id"`

	// **参数解释**：语言类型。 **约束限制**：不涉及 **取值范围**： - zh-cn：中文 - en-us：英文  **默认取值**：en-us。
	XLanguage *ListBackupJobsRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及 **取值范围**：application/json。 **默认取值**：不涉及
	ContentType ListBackupJobsRequestContentType `json:"Content-Type"`

	// **参数解释**：每页返回的数据条数，用于分页控制。 **约束限制**：不涉及 **取值范围**：1到100之间（含1和100）的整数。 **默认取值**：10。
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**：分页偏移量，从0开始。 **约束限制**：不涉及 **取值范围**：大于等于0。 **默认取值**：0。
	Offset *int32 `json:"offset,omitempty"`

	// **参数解释**：备份任务类型。 **约束限制**：不涉及 **取值范围**： - SCHEDULED：定时备份任务 - ONE_TIME：即时备份任务  **默认取值**：不涉及
	JobType *string `json:"job_type,omitempty"`

	// **参数解释**：关键字搜索，支持按名称或任务ID进行模糊匹配，不传则返回所有符合条件的记录。 **约束限制**：不涉及 **取值范围**：长度为1-255个字符。 **默认取值**：不涉及
	Keyword *string `json:"keyword,omitempty"`

	// **参数解释**：排序字段。 **约束限制**：不涉及 **取值范围**： - create_time：创建时间 - update_time：更新时间  **默认取值**：create_time。
	SortKey *ListBackupJobsRequestSortKey `json:"sort_key,omitempty"`

	// **参数解释**：排序方向。 **约束限制**：不涉及 **取值范围**： - asc：升序 - desc：降序  **默认取值**：desc。
	SortDir *ListBackupJobsRequestSortDir `json:"sort_dir,omitempty"`
}

func (o ListBackupJobsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListBackupJobsRequest struct{}"
	}

	return strings.Join([]string{"ListBackupJobsRequest", string(data)}, " ")
}

type ListBackupJobsRequestXLanguage struct {
	value string
}

type ListBackupJobsRequestXLanguageEnum struct {
	ZH_CN ListBackupJobsRequestXLanguage
	EN_US ListBackupJobsRequestXLanguage
}

func GetListBackupJobsRequestXLanguageEnum() ListBackupJobsRequestXLanguageEnum {
	return ListBackupJobsRequestXLanguageEnum{
		ZH_CN: ListBackupJobsRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: ListBackupJobsRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c ListBackupJobsRequestXLanguage) Value() string {
	return c.value
}

func (c ListBackupJobsRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListBackupJobsRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type ListBackupJobsRequestContentType struct {
	value string
}

type ListBackupJobsRequestContentTypeEnum struct {
	APPLICATION_JSON ListBackupJobsRequestContentType
}

func GetListBackupJobsRequestContentTypeEnum() ListBackupJobsRequestContentTypeEnum {
	return ListBackupJobsRequestContentTypeEnum{
		APPLICATION_JSON: ListBackupJobsRequestContentType{
			value: "application/json",
		},
	}
}

func (c ListBackupJobsRequestContentType) Value() string {
	return c.value
}

func (c ListBackupJobsRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListBackupJobsRequestContentType) UnmarshalJSON(b []byte) error {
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

type ListBackupJobsRequestSortKey struct {
	value string
}

type ListBackupJobsRequestSortKeyEnum struct {
	CREATE_TIME ListBackupJobsRequestSortKey
	UPDATE_TIME ListBackupJobsRequestSortKey
}

func GetListBackupJobsRequestSortKeyEnum() ListBackupJobsRequestSortKeyEnum {
	return ListBackupJobsRequestSortKeyEnum{
		CREATE_TIME: ListBackupJobsRequestSortKey{
			value: "create_time",
		},
		UPDATE_TIME: ListBackupJobsRequestSortKey{
			value: "update_time",
		},
	}
}

func (c ListBackupJobsRequestSortKey) Value() string {
	return c.value
}

func (c ListBackupJobsRequestSortKey) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListBackupJobsRequestSortKey) UnmarshalJSON(b []byte) error {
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

type ListBackupJobsRequestSortDir struct {
	value string
}

type ListBackupJobsRequestSortDirEnum struct {
	ASC  ListBackupJobsRequestSortDir
	DESC ListBackupJobsRequestSortDir
}

func GetListBackupJobsRequestSortDirEnum() ListBackupJobsRequestSortDirEnum {
	return ListBackupJobsRequestSortDirEnum{
		ASC: ListBackupJobsRequestSortDir{
			value: "asc",
		},
		DESC: ListBackupJobsRequestSortDir{
			value: "desc",
		},
	}
}

func (c ListBackupJobsRequestSortDir) Value() string {
	return c.value
}

func (c ListBackupJobsRequestSortDir) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListBackupJobsRequestSortDir) UnmarshalJSON(b []byte) error {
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
