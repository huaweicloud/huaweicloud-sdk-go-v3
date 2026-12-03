package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListServerHdaDetailsRequest Request Object
type ListServerHdaDetailsRequest struct {

	// 查询的偏移量，默认值0。
	Offset *int32 `json:"offset,omitempty"`

	// 查询的数量，值区间[1-100]，默认值10。
	Limit *int32 `json:"limit,omitempty"`

	// 服务器id。
	ServerId *string `json:"server_id,omitempty"`

	// 服务器组id。
	ServerGroupId *string `json:"server_group_id,omitempty"`

	// 服务器名称。
	ServerName *string `json:"server_name,omitempty"`

	// HDA版本号。
	AgentVersion *string `json:"agent_version,omitempty"`

	// 操作系统类型： * `Windows` - Windows操作系统 * `Linux` - Linux操作系统
	OsType *ListServerHdaDetailsRequestOsType `json:"os_type,omitempty"`
}

func (o ListServerHdaDetailsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListServerHdaDetailsRequest struct{}"
	}

	return strings.Join([]string{"ListServerHdaDetailsRequest", string(data)}, " ")
}

type ListServerHdaDetailsRequestOsType struct {
	value string
}

type ListServerHdaDetailsRequestOsTypeEnum struct {
	WINDOWS ListServerHdaDetailsRequestOsType
	LINUX   ListServerHdaDetailsRequestOsType
}

func GetListServerHdaDetailsRequestOsTypeEnum() ListServerHdaDetailsRequestOsTypeEnum {
	return ListServerHdaDetailsRequestOsTypeEnum{
		WINDOWS: ListServerHdaDetailsRequestOsType{
			value: "Windows",
		},
		LINUX: ListServerHdaDetailsRequestOsType{
			value: "Linux",
		},
	}
}

func (c ListServerHdaDetailsRequestOsType) Value() string {
	return c.value
}

func (c ListServerHdaDetailsRequestOsType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListServerHdaDetailsRequestOsType) UnmarshalJSON(b []byte) error {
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
