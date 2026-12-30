package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// VolumeTypeDetail **参数解释**：磁盘类型及其在各可用区的售卖状态。 **约束限制**：不涉及。 **取值范围**：不涉及。 **默认取值**：不涉及。
type VolumeTypeDetail struct {

	// **参数解释**：磁盘类型。 **取值范围**：COMMON：普通IOHIGH：高IONORMALHIGH：通用型SSDULTRAHIGH：超高IOEXTREMEHIGH：极速型SSD
	VolumeType VolumeTypeDetailVolumeType `json:"volume_type"`

	// **参数解释**：该磁盘类型在本区域各可用区的售卖状态，每个元素是以可用区编码为键、售卖状态为值的对象。 **取值范围**：数组元素个数1-64。 - normal：可售 - sellout：当前不可售
	AzStatus []map[string]string `json:"az_status"`
}

func (o VolumeTypeDetail) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "VolumeTypeDetail struct{}"
	}

	return strings.Join([]string{"VolumeTypeDetail", string(data)}, " ")
}

type VolumeTypeDetailVolumeType struct {
	value string
}

type VolumeTypeDetailVolumeTypeEnum struct {
	COMMON      VolumeTypeDetailVolumeType
	HIGH        VolumeTypeDetailVolumeType
	NORMALHIGH  VolumeTypeDetailVolumeType
	ULTRAHIGH   VolumeTypeDetailVolumeType
	EXTREMEHIGH VolumeTypeDetailVolumeType
}

func GetVolumeTypeDetailVolumeTypeEnum() VolumeTypeDetailVolumeTypeEnum {
	return VolumeTypeDetailVolumeTypeEnum{
		COMMON: VolumeTypeDetailVolumeType{
			value: "COMMON",
		},
		HIGH: VolumeTypeDetailVolumeType{
			value: "HIGH",
		},
		NORMALHIGH: VolumeTypeDetailVolumeType{
			value: "NORMALHIGH",
		},
		ULTRAHIGH: VolumeTypeDetailVolumeType{
			value: "ULTRAHIGH",
		},
		EXTREMEHIGH: VolumeTypeDetailVolumeType{
			value: "EXTREMEHIGH",
		},
	}
}

func (c VolumeTypeDetailVolumeType) Value() string {
	return c.value
}

func (c VolumeTypeDetailVolumeType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *VolumeTypeDetailVolumeType) UnmarshalJSON(b []byte) error {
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
