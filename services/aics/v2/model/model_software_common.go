package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

type SoftwareCommon struct {

	// **参数解释**: 软件版本号。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	Version string `json:"version"`

	// **参数解释**: 按芯片类型过滤软件。 **约束限制**: 不涉及。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。 **默认取值**: 不涉及。
	Family string `json:"family"`

	// **参数解释**: 按软件类型规格筛选软件。 **约束限制**: 不涉及。 **取值范围**:  - ASCEND_HDK：昇腾HDK。  **默认取值**: 不涉及。
	SoftwareType SoftwareCommonSoftwareType `json:"software_type"`

	// **参数解释**: 软件版本描述信息。 **取值范围**: 长度1-256。
	Description *string `json:"description,omitempty"`

	// **参数解释**: 软件状态。 **约束限制**: 不涉及。 **取值范围**:  - ACTIVE：可用。 - INACTIVE：不可用。
	Status SoftwareCommonStatus `json:"status"`
}

func (o SoftwareCommon) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SoftwareCommon struct{}"
	}

	return strings.Join([]string{"SoftwareCommon", string(data)}, " ")
}

type SoftwareCommonSoftwareType struct {
	value string
}

type SoftwareCommonSoftwareTypeEnum struct {
	ASCEND_HDK SoftwareCommonSoftwareType
}

func GetSoftwareCommonSoftwareTypeEnum() SoftwareCommonSoftwareTypeEnum {
	return SoftwareCommonSoftwareTypeEnum{
		ASCEND_HDK: SoftwareCommonSoftwareType{
			value: "ASCEND_HDK",
		},
	}
}

func (c SoftwareCommonSoftwareType) Value() string {
	return c.value
}

func (c SoftwareCommonSoftwareType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *SoftwareCommonSoftwareType) UnmarshalJSON(b []byte) error {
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

type SoftwareCommonStatus struct {
	value string
}

type SoftwareCommonStatusEnum struct {
	ACTIVE   SoftwareCommonStatus
	INACTIVE SoftwareCommonStatus
}

func GetSoftwareCommonStatusEnum() SoftwareCommonStatusEnum {
	return SoftwareCommonStatusEnum{
		ACTIVE: SoftwareCommonStatus{
			value: "ACTIVE",
		},
		INACTIVE: SoftwareCommonStatus{
			value: "INACTIVE",
		},
	}
}

func (c SoftwareCommonStatus) Value() string {
	return c.value
}

func (c SoftwareCommonStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *SoftwareCommonStatus) UnmarshalJSON(b []byte) error {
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
