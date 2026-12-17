package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

type PageRespInfo struct {

	// 阻断页面类型。自定义阻断页面时。 - application/json - text/html - text/xml。
	ContentType *PageRespInfoContentType `json:"content_type,omitempty"`

	// 阻断页面内容。自定义阻断页面时必填，最长8192字符。
	Content *string `json:"content,omitempty"`
}

func (o PageRespInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "PageRespInfo struct{}"
	}

	return strings.Join([]string{"PageRespInfo", string(data)}, " ")
}

type PageRespInfoContentType struct {
	value string
}

type PageRespInfoContentTypeEnum struct {
	APPLICATION_JSON PageRespInfoContentType
	TEXT_HTML        PageRespInfoContentType
	TEXT_XML         PageRespInfoContentType
}

func GetPageRespInfoContentTypeEnum() PageRespInfoContentTypeEnum {
	return PageRespInfoContentTypeEnum{
		APPLICATION_JSON: PageRespInfoContentType{
			value: "application/json",
		},
		TEXT_HTML: PageRespInfoContentType{
			value: "text/html",
		},
		TEXT_XML: PageRespInfoContentType{
			value: "text/xml",
		},
	}
}

func (c PageRespInfoContentType) Value() string {
	return c.value
}

func (c PageRespInfoContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *PageRespInfoContentType) UnmarshalJSON(b []byte) error {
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
