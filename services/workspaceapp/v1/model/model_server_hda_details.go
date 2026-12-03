package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ServerHdaDetails 服务器的accessAgent详细信息。
type ServerHdaDetails struct {

	// 服务器id。
	ServerId *string `json:"server_id,omitempty"`

	// 机器名称。
	MachineName *string `json:"machine_name,omitempty"`

	// 服务器维护状态： - true : 维护态的实例。 - false: 非维护态的实例。
	MaintainStatus *bool `json:"maintain_status,omitempty"`

	// 服务器名称。
	ServerName *string `json:"server_name,omitempty"`

	// 服务器组id。
	ServerGroupId *string `json:"server_group_id,omitempty"`

	// 服务器组名称。
	ServerGroupName *string `json:"server_group_name,omitempty"`

	// 服务器的sid。
	Sid *string `json:"sid,omitempty"`

	// 会话数量。
	SessionCount *int32 `json:"session_count,omitempty"`

	Status *ServerStatus `json:"status,omitempty"`

	// 当前的accessAgent版本。
	CurrentVersion *string `json:"current_version,omitempty"`

	// 操作系统类型： * `Windows` - Windows操作系统 * `Linux` - Linux操作系统
	OsType *ServerHdaDetailsOsType `json:"os_type,omitempty"`
}

func (o ServerHdaDetails) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ServerHdaDetails struct{}"
	}

	return strings.Join([]string{"ServerHdaDetails", string(data)}, " ")
}

type ServerHdaDetailsOsType struct {
	value string
}

type ServerHdaDetailsOsTypeEnum struct {
	WINDOWS ServerHdaDetailsOsType
	LINUX   ServerHdaDetailsOsType
}

func GetServerHdaDetailsOsTypeEnum() ServerHdaDetailsOsTypeEnum {
	return ServerHdaDetailsOsTypeEnum{
		WINDOWS: ServerHdaDetailsOsType{
			value: "Windows",
		},
		LINUX: ServerHdaDetailsOsType{
			value: "Linux",
		},
	}
}

func (c ServerHdaDetailsOsType) Value() string {
	return c.value
}

func (c ServerHdaDetailsOsType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ServerHdaDetailsOsType) UnmarshalJSON(b []byte) error {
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
