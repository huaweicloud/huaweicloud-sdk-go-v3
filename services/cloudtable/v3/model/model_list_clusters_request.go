package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListClustersRequest Request Object
type ListClustersRequest struct {

	// **参数解释**：语言类型。 **约束限制**：不涉及 **取值范围**： - zh-cn：中文 - en-us：英文  **默认取值**：en-us。
	XLanguage *ListClustersRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及 **取值范围**：application/json。 **默认取值**：不涉及
	ContentType ListClustersRequestContentType `json:"Content-Type"`

	// **参数解释**：分页偏移量，从0开始。 **约束限制**：不涉及 **取值范围**：大于等于0。 **默认取值**：0。
	Offset *int32 `json:"offset,omitempty"`

	// **参数解释**：每页返回的数据条数，用于分页控制。 **约束限制**：不涉及 **取值范围**：1到100之间（含1和100）的整数。 **默认取值**：10。
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**：企业项目ID。 **约束限制**：不涉及 **取值范围**：只能由英文字母和数字组成，且长度为1-64个字符，传all表示查询全部企业项目下的集群。 **默认取值**：不涉及
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`

	// **参数解释**：按集群ID精确过滤。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字以及“-”组成，且长度为1-64个字符。 **默认取值**：不涉及
	ClusterId *string `json:"cluster_id,omitempty"`

	// **参数解释**：按集群名称过滤。 **约束限制**：不涉及 **取值范围**：只能由英文字母、数字及“-”组成，以英文字母开头，且长度为4-64个字符。 **默认取值**：不涉及
	ClusterName *string `json:"cluster_name,omitempty"`
}

func (o ListClustersRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListClustersRequest struct{}"
	}

	return strings.Join([]string{"ListClustersRequest", string(data)}, " ")
}

type ListClustersRequestXLanguage struct {
	value string
}

type ListClustersRequestXLanguageEnum struct {
	ZH_CN ListClustersRequestXLanguage
	EN_US ListClustersRequestXLanguage
}

func GetListClustersRequestXLanguageEnum() ListClustersRequestXLanguageEnum {
	return ListClustersRequestXLanguageEnum{
		ZH_CN: ListClustersRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: ListClustersRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c ListClustersRequestXLanguage) Value() string {
	return c.value
}

func (c ListClustersRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListClustersRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type ListClustersRequestContentType struct {
	value string
}

type ListClustersRequestContentTypeEnum struct {
	APPLICATION_JSON ListClustersRequestContentType
}

func GetListClustersRequestContentTypeEnum() ListClustersRequestContentTypeEnum {
	return ListClustersRequestContentTypeEnum{
		APPLICATION_JSON: ListClustersRequestContentType{
			value: "application/json",
		},
	}
}

func (c ListClustersRequestContentType) Value() string {
	return c.value
}

func (c ListClustersRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListClustersRequestContentType) UnmarshalJSON(b []byte) error {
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
