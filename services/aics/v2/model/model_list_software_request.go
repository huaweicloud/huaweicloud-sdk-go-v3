package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListSoftwareRequest Request Object
type ListSoftwareRequest struct {

	// **参数解释**: 分页查询单页记录数量。 **约束限制**: 不涉及。 **取值范围**: 1~100。 **默认取值**: 20。
	Limit *int32 `json:"limit,omitempty"`

	// **参数解释**: 分页标记，本次请求获取该标记后的资源，base64编码。 **约束限制**: 不涉及。 **取值范围**: 不涉及。 **默认取值**: 不涉及。
	Marker *string `json:"marker,omitempty"`

	// **参数解释**: 按软件类型规格筛选软件。 **约束限制**: 不涉及。 **取值范围**:  - ASCEND_HDK：昇腾HDK。  **默认取值**: 不涉及。
	SoftwareType *ListSoftwareRequestSoftwareType `json:"software_type,omitempty"`

	// **参数解释**: 规格族名称，用于按规格族过滤查询结果。 **约束限制**: 不涉及。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **默认取值**: 不涉及。
	Family *string `json:"family,omitempty"`

	// **参数解释**: 软件状态。 **约束限制**: 不涉及。 **取值范围**:  - ACTIVE：可用。 - INACTIVE：不可用。  **默认取值**: 不涉及。
	Status *ListSoftwareRequestStatus `json:"status,omitempty"`

	// **参数解释**: 按软件版本号过滤。 **约束限制**: 不涉及。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **默认取值**: 不涉及。
	Version *string `json:"version,omitempty"`
}

func (o ListSoftwareRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListSoftwareRequest struct{}"
	}

	return strings.Join([]string{"ListSoftwareRequest", string(data)}, " ")
}

type ListSoftwareRequestSoftwareType struct {
	value string
}

type ListSoftwareRequestSoftwareTypeEnum struct {
	ASCEND_HDK ListSoftwareRequestSoftwareType
}

func GetListSoftwareRequestSoftwareTypeEnum() ListSoftwareRequestSoftwareTypeEnum {
	return ListSoftwareRequestSoftwareTypeEnum{
		ASCEND_HDK: ListSoftwareRequestSoftwareType{
			value: "ASCEND_HDK",
		},
	}
}

func (c ListSoftwareRequestSoftwareType) Value() string {
	return c.value
}

func (c ListSoftwareRequestSoftwareType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListSoftwareRequestSoftwareType) UnmarshalJSON(b []byte) error {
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

type ListSoftwareRequestStatus struct {
	value string
}

type ListSoftwareRequestStatusEnum struct {
	ACTIVE   ListSoftwareRequestStatus
	INACTIVE ListSoftwareRequestStatus
}

func GetListSoftwareRequestStatusEnum() ListSoftwareRequestStatusEnum {
	return ListSoftwareRequestStatusEnum{
		ACTIVE: ListSoftwareRequestStatus{
			value: "ACTIVE",
		},
		INACTIVE: ListSoftwareRequestStatus{
			value: "INACTIVE",
		},
	}
}

func (c ListSoftwareRequestStatus) Value() string {
	return c.value
}

func (c ListSoftwareRequestStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListSoftwareRequestStatus) UnmarshalJSON(b []byte) error {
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
