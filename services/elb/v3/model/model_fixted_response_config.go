package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// FixtedResponseConfig **参数解释**： 固定返回页面的配置。  [不支持该字段，请勿使用。](tag:hcso_dt)  [荷兰region不支持该字段，请勿使用。](tag:dt)
type FixtedResponseConfig struct {

	// **参数解释**： 返回码。  **取值范围**： 200~299、400~499和500~599。
	StatusCode string `json:"status_code"`

	// **参数解释**： 返回body的格式。  **取值范围**： - text/plain：纯文本格式。 - text/css：CSS样式表格式。 - text/html：HTML格式。 - application/javascript：JavaScript脚本格式。 - application/json：JSON格式。
	ContentType FixtedResponseConfigContentType `json:"content_type"`

	// **参数解释**： 返回消息内容。  **取值范围**： 不涉及
	MessageBody string `json:"message_body"`

	InsertHeadersConfig *InsertHeadersConfig `json:"insert_headers_config,omitempty"`

	RemoveHeadersConfig *RemoveHeadersConfig `json:"remove_headers_config,omitempty"`

	TrafficLimitConfig *TrafficLimitConfig `json:"traffic_limit_config,omitempty"`
}

func (o FixtedResponseConfig) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "FixtedResponseConfig struct{}"
	}

	return strings.Join([]string{"FixtedResponseConfig", string(data)}, " ")
}

type FixtedResponseConfigContentType struct {
	value string
}

type FixtedResponseConfigContentTypeEnum struct {
	TEXT_PLAIN             FixtedResponseConfigContentType
	TEXT_CSS               FixtedResponseConfigContentType
	TEXT_HTML              FixtedResponseConfigContentType
	APPLICATION_JAVASCRIPT FixtedResponseConfigContentType
	APPLICATION_JSON       FixtedResponseConfigContentType
}

func GetFixtedResponseConfigContentTypeEnum() FixtedResponseConfigContentTypeEnum {
	return FixtedResponseConfigContentTypeEnum{
		TEXT_PLAIN: FixtedResponseConfigContentType{
			value: "text/plain",
		},
		TEXT_CSS: FixtedResponseConfigContentType{
			value: "text/css",
		},
		TEXT_HTML: FixtedResponseConfigContentType{
			value: "text/html",
		},
		APPLICATION_JAVASCRIPT: FixtedResponseConfigContentType{
			value: "application/javascript",
		},
		APPLICATION_JSON: FixtedResponseConfigContentType{
			value: "application/json",
		},
	}
}

func (c FixtedResponseConfigContentType) Value() string {
	return c.value
}

func (c FixtedResponseConfigContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *FixtedResponseConfigContentType) UnmarshalJSON(b []byte) error {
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
