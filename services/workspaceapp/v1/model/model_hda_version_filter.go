package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// HdaVersionFilter HDA版本过滤条件。
type HdaVersionFilter struct {

	// HDA版本号。
	AgentVersion string `json:"agent_version"`

	// 操作系统类型： * `Windows` - Windows操作系统 * `Linux` - Linux操作系统
	OsType HdaVersionFilterOsType `json:"os_type"`
}

func (o HdaVersionFilter) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "HdaVersionFilter struct{}"
	}

	return strings.Join([]string{"HdaVersionFilter", string(data)}, " ")
}

type HdaVersionFilterOsType struct {
	value string
}

type HdaVersionFilterOsTypeEnum struct {
	WINDOWS HdaVersionFilterOsType
	LINUX   HdaVersionFilterOsType
}

func GetHdaVersionFilterOsTypeEnum() HdaVersionFilterOsTypeEnum {
	return HdaVersionFilterOsTypeEnum{
		WINDOWS: HdaVersionFilterOsType{
			value: "Windows",
		},
		LINUX: HdaVersionFilterOsType{
			value: "Linux",
		},
	}
}

func (c HdaVersionFilterOsType) Value() string {
	return c.value
}

func (c HdaVersionFilterOsType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *HdaVersionFilterOsType) UnmarshalJSON(b []byte) error {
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
