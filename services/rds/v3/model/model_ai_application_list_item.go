package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// AiApplicationListItem 应用列表项（精简）。
type AiApplicationListItem struct {
	Id *string `json:"id,omitempty"`

	Name *string `json:"name,omitempty"`

	// 部署模式。Single为单机，Ha为主备。
	Mode *AiApplicationListItemMode `json:"mode,omitempty"`

	Status *string `json:"status,omitempty"`

	// 关联的PG实例ID。
	ManagedInstanceId *string `json:"managed_instance_id,omitempty"`
}

func (o AiApplicationListItem) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "AiApplicationListItem struct{}"
	}

	return strings.Join([]string{"AiApplicationListItem", string(data)}, " ")
}

type AiApplicationListItemMode struct {
	value string
}

type AiApplicationListItemModeEnum struct {
	SINGLE AiApplicationListItemMode
	HA     AiApplicationListItemMode
}

func GetAiApplicationListItemModeEnum() AiApplicationListItemModeEnum {
	return AiApplicationListItemModeEnum{
		SINGLE: AiApplicationListItemMode{
			value: "Single",
		},
		HA: AiApplicationListItemMode{
			value: "Ha",
		},
	}
}

func (c AiApplicationListItemMode) Value() string {
	return c.value
}

func (c AiApplicationListItemMode) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *AiApplicationListItemMode) UnmarshalJSON(b []byte) error {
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
