package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListBackupsRequest Request Object
type ListBackupsRequest struct {

	// **参数解释**：集群 ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.xml)。 **约束限制**：不涉及。 **取值范围**：长度 1-255 个字符。 **默认取值**：不涉及。
	ClusterId string `json:"cluster_id"`

	// **参数解释**：语言类型。 **约束限制**：不涉及。 **取值范围**：zh-cn、en-us。 **默认取值**：en-us。
	XLanguage *ListBackupsRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及。 **取值范围**：application/json。 **默认取值**：application/json。
	ContentType ListBackupsRequestContentType `json:"Content-Type"`

	// **参数解释**：每页返回的数据条数，用于分页控制。 **约束限制**：不涉及。 **取值范围**：[1,100]。 **默认取值**：10。
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**：分页偏移量，从 0 开始。 **约束限制**：不涉及。 **取值范围**：大于等于 0。 **默认取值**：0。
	Offset *int32 `json:"offset,omitempty"`

	// **参数解释**：备份来源，AUTO 为定时任务备份，MANUAL 为手动备份。 **约束限制**：不涉及。 **取值范围**：长度 1-255 个字符。 **默认取值**：不涉及。
	BackupSource *string `json:"backup_source,omitempty"`

	// **参数解释**：关键字搜索，支持按名称或任务ID进行模糊匹配；不传则返回所有符合条件的记录。 **约束限制**：不涉及。 **取值范围**：长度 1-255 个字符。 **默认取值**：不涉及。
	Keyword *string `json:"keyword,omitempty"`

	// **参数解释**：排序字段。 **约束限制**：不涉及。 **取值范围**：create_time（创建时间）。 **默认取值**：create_time。
	SortKey *ListBackupsRequestSortKey `json:"sort_key,omitempty"`

	// **参数解释**：排序方向。 **约束限制**：不涉及。 **取值范围**：asc（升序）、desc（降序）。 **默认取值**：desc，表示降序。
	SortDir *ListBackupsRequestSortDir `json:"sort_dir,omitempty"`
}

func (o ListBackupsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListBackupsRequest struct{}"
	}

	return strings.Join([]string{"ListBackupsRequest", string(data)}, " ")
}

type ListBackupsRequestXLanguage struct {
	value string
}

type ListBackupsRequestXLanguageEnum struct {
	ZH_CN ListBackupsRequestXLanguage
	EN_US ListBackupsRequestXLanguage
}

func GetListBackupsRequestXLanguageEnum() ListBackupsRequestXLanguageEnum {
	return ListBackupsRequestXLanguageEnum{
		ZH_CN: ListBackupsRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: ListBackupsRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c ListBackupsRequestXLanguage) Value() string {
	return c.value
}

func (c ListBackupsRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListBackupsRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type ListBackupsRequestContentType struct {
	value string
}

type ListBackupsRequestContentTypeEnum struct {
	APPLICATION_JSON ListBackupsRequestContentType
}

func GetListBackupsRequestContentTypeEnum() ListBackupsRequestContentTypeEnum {
	return ListBackupsRequestContentTypeEnum{
		APPLICATION_JSON: ListBackupsRequestContentType{
			value: "application/json",
		},
	}
}

func (c ListBackupsRequestContentType) Value() string {
	return c.value
}

func (c ListBackupsRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListBackupsRequestContentType) UnmarshalJSON(b []byte) error {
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

type ListBackupsRequestSortKey struct {
	value string
}

type ListBackupsRequestSortKeyEnum struct {
	CREATE_TIME ListBackupsRequestSortKey
}

func GetListBackupsRequestSortKeyEnum() ListBackupsRequestSortKeyEnum {
	return ListBackupsRequestSortKeyEnum{
		CREATE_TIME: ListBackupsRequestSortKey{
			value: "create_time",
		},
	}
}

func (c ListBackupsRequestSortKey) Value() string {
	return c.value
}

func (c ListBackupsRequestSortKey) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListBackupsRequestSortKey) UnmarshalJSON(b []byte) error {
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

type ListBackupsRequestSortDir struct {
	value string
}

type ListBackupsRequestSortDirEnum struct {
	ASC  ListBackupsRequestSortDir
	DESC ListBackupsRequestSortDir
}

func GetListBackupsRequestSortDirEnum() ListBackupsRequestSortDirEnum {
	return ListBackupsRequestSortDirEnum{
		ASC: ListBackupsRequestSortDir{
			value: "asc",
		},
		DESC: ListBackupsRequestSortDir{
			value: "desc",
		},
	}
}

func (c ListBackupsRequestSortDir) Value() string {
	return c.value
}

func (c ListBackupsRequestSortDir) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListBackupsRequestSortDir) UnmarshalJSON(b []byte) error {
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
