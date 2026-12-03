package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ExportClientVersionUsersRequest Request Object
type ExportClientVersionUsersRequest struct {

	// 客户端版本号。
	ClientVersion string `json:"client_version"`

	// 操作系统类型（Linux/Windows/Android/Mac）。
	OsType string `json:"os_type"`

	// 用户名（模糊匹配）。
	UserName *string `json:"user_name,omitempty"`

	// 终端IP（精确匹配）。
	ClientIp *string `json:"client_ip,omitempty"`

	// 终端MAC地址（精确匹配）。
	ClientMac *string `json:"client_mac,omitempty"`

	// 最近连接时间起始（UTC ISO 8601格式，如2026-07-10T03:52:37Z）。
	LastConnectTimeStart *string `json:"last_connect_time_start,omitempty"`

	// 最近连接时间截止（UTC ISO 8601格式，如2026-07-10T03:52:37Z）。
	LastConnectTimeEnd *string `json:"last_connect_time_end,omitempty"`

	// 导出文件语言（zh-cn/en-us）。
	Language ExportClientVersionUsersRequestLanguage `json:"language"`

	// 时区标识（IANA时区ID，如 Asia/Shanghai；或UTC偏移，如 +08:00）。不传时导出文件中last_login_time按UTC返回，传入时按指定时区转换。
	Timezone *string `json:"timezone,omitempty"`
}

func (o ExportClientVersionUsersRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ExportClientVersionUsersRequest struct{}"
	}

	return strings.Join([]string{"ExportClientVersionUsersRequest", string(data)}, " ")
}

type ExportClientVersionUsersRequestLanguage struct {
	value string
}

type ExportClientVersionUsersRequestLanguageEnum struct {
	ZH_CN ExportClientVersionUsersRequestLanguage
	EN_US ExportClientVersionUsersRequestLanguage
}

func GetExportClientVersionUsersRequestLanguageEnum() ExportClientVersionUsersRequestLanguageEnum {
	return ExportClientVersionUsersRequestLanguageEnum{
		ZH_CN: ExportClientVersionUsersRequestLanguage{
			value: "zh-cn",
		},
		EN_US: ExportClientVersionUsersRequestLanguage{
			value: "en-us",
		},
	}
}

func (c ExportClientVersionUsersRequestLanguage) Value() string {
	return c.value
}

func (c ExportClientVersionUsersRequestLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ExportClientVersionUsersRequestLanguage) UnmarshalJSON(b []byte) error {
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
