package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

type Software struct {

	// **参数解释**: 软件版本号。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	Version string `json:"version"`

	// **参数解释**: 按芯片类型过滤软件。 **约束限制**: 不涉及。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **默认取值**: 不涉及。
	Family string `json:"family"`

	// **参数解释**: 按软件类型规格筛选软件。 **约束限制**: 不涉及。 **取值范围**:  - ASCEND_HDK：昇腾HDK。  **默认取值**: 不涉及。
	SoftwareType SoftwareSoftwareType `json:"software_type"`

	// **参数解释**: 软件版本描述信息。 **取值范围**: 长度1-256。
	Description *string `json:"description,omitempty"`

	// **参数解释**: 软件状态。 **约束限制**: 不涉及。 **取值范围**:  - ACTIVE：可用。 - INACTIVE：不可用。
	Status SoftwareStatus `json:"status"`

	// **参数解释**: 软件包列表。 **取值范围**: 软件包数量最多10个。
	Files *[]SoftwareFile `json:"files,omitempty"`
}

func (o Software) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "Software struct{}"
	}

	return strings.Join([]string{"Software", string(data)}, " ")
}

type SoftwareSoftwareType struct {
	value string
}

type SoftwareSoftwareTypeEnum struct {
	ASCEND_HDK SoftwareSoftwareType
}

func GetSoftwareSoftwareTypeEnum() SoftwareSoftwareTypeEnum {
	return SoftwareSoftwareTypeEnum{
		ASCEND_HDK: SoftwareSoftwareType{
			value: "ASCEND_HDK",
		},
	}
}

func (c SoftwareSoftwareType) Value() string {
	return c.value
}

func (c SoftwareSoftwareType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *SoftwareSoftwareType) UnmarshalJSON(b []byte) error {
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

type SoftwareStatus struct {
	value string
}

type SoftwareStatusEnum struct {
	ACTIVE   SoftwareStatus
	INACTIVE SoftwareStatus
}

func GetSoftwareStatusEnum() SoftwareStatusEnum {
	return SoftwareStatusEnum{
		ACTIVE: SoftwareStatus{
			value: "ACTIVE",
		},
		INACTIVE: SoftwareStatus{
			value: "INACTIVE",
		},
	}
}

func (c SoftwareStatus) Value() string {
	return c.value
}

func (c SoftwareStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *SoftwareStatus) UnmarshalJSON(b []byte) error {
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
