package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ExportServerHdaDetailsRequest Request Object
type ExportServerHdaDetailsRequest struct {

	// 服务器id。
	ServerId *string `json:"server_id,omitempty"`

	// 服务器组id。
	ServerGroupId *string `json:"server_group_id,omitempty"`

	// 服务器名称。
	ServerName *string `json:"server_name,omitempty"`

	// HDA版本号。
	AgentVersion *string `json:"agent_version,omitempty"`

	// 操作系统类型： * `Windows` - Windows操作系统 * `Linux` - Linux操作系统
	OsType *ExportServerHdaDetailsRequestOsType `json:"os_type,omitempty"`

	// 导出语言： * `zh-cn` - 中文 * `en-us` - 英文
	Language *ExportServerHdaDetailsRequestLanguage `json:"language,omitempty"`
}

func (o ExportServerHdaDetailsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ExportServerHdaDetailsRequest struct{}"
	}

	return strings.Join([]string{"ExportServerHdaDetailsRequest", string(data)}, " ")
}

type ExportServerHdaDetailsRequestOsType struct {
	value string
}

type ExportServerHdaDetailsRequestOsTypeEnum struct {
	WINDOWS ExportServerHdaDetailsRequestOsType
	LINUX   ExportServerHdaDetailsRequestOsType
}

func GetExportServerHdaDetailsRequestOsTypeEnum() ExportServerHdaDetailsRequestOsTypeEnum {
	return ExportServerHdaDetailsRequestOsTypeEnum{
		WINDOWS: ExportServerHdaDetailsRequestOsType{
			value: "Windows",
		},
		LINUX: ExportServerHdaDetailsRequestOsType{
			value: "Linux",
		},
	}
}

func (c ExportServerHdaDetailsRequestOsType) Value() string {
	return c.value
}

func (c ExportServerHdaDetailsRequestOsType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ExportServerHdaDetailsRequestOsType) UnmarshalJSON(b []byte) error {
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

type ExportServerHdaDetailsRequestLanguage struct {
	value string
}

type ExportServerHdaDetailsRequestLanguageEnum struct {
	ZH_CN ExportServerHdaDetailsRequestLanguage
	EN_US ExportServerHdaDetailsRequestLanguage
}

func GetExportServerHdaDetailsRequestLanguageEnum() ExportServerHdaDetailsRequestLanguageEnum {
	return ExportServerHdaDetailsRequestLanguageEnum{
		ZH_CN: ExportServerHdaDetailsRequestLanguage{
			value: "zh-cn",
		},
		EN_US: ExportServerHdaDetailsRequestLanguage{
			value: "en-us",
		},
	}
}

func (c ExportServerHdaDetailsRequestLanguage) Value() string {
	return c.value
}

func (c ExportServerHdaDetailsRequestLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ExportServerHdaDetailsRequestLanguage) UnmarshalJSON(b []byte) error {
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
