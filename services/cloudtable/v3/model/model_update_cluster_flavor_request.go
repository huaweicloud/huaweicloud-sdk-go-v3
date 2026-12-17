package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// UpdateClusterFlavorRequest Request Object
type UpdateClusterFlavorRequest struct {

	// **参数解释**：集群 ID。获取方法，请参见[获取集群ID](cloudtable_api_0016.xml)。 **约束限制**：不涉及。 **取值范围**：长度 1-255 个字符。 **默认取值**：不涉及。
	ClusterId string `json:"cluster_id"`

	// **参数解释**：指定待变更规格的节点类型。 frontend 为 Doris 与 StarRocks 的 FE 节点，backend 为 Doris 与 StarRocks 的 BE 节点， server 为 ClickHouse 的 server 节点，zookeeper 为 ClickHouse 的 zookeeper 节点， regionserver 为 HBase 的 RegionServer 节点，hmaster 为 HBase 的 Master 节点。 **约束限制**：必填；取值大小写不敏感。取值需与集群引擎匹配，否则返回组件名错误。 **取值范围**：frontend、backend、regionserver、hmaster、server、zookeeper。 **默认取值**：不涉及。
	InstanceType UpdateClusterFlavorRequestInstanceType `json:"instance_type"`

	// **参数解释**：语言类型。 **约束限制**：不涉及。 **取值范围**：zh-cn、en-us。 **默认取值**：en-us。
	XLanguage *UpdateClusterFlavorRequestXLanguage `json:"X-Language,omitempty"`

	// **参数解释**：请求内容类型。 **约束限制**：不涉及。 **取值范围**：application/json。 **默认取值**：application/json。
	ContentType UpdateClusterFlavorRequestContentType `json:"Content-Type"`

	Body *UpdateClusterFlavorRequestBody `json:"body,omitempty"`
}

func (o UpdateClusterFlavorRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateClusterFlavorRequest struct{}"
	}

	return strings.Join([]string{"UpdateClusterFlavorRequest", string(data)}, " ")
}

type UpdateClusterFlavorRequestInstanceType struct {
	value string
}

type UpdateClusterFlavorRequestInstanceTypeEnum struct {
	FRONTEND     UpdateClusterFlavorRequestInstanceType
	BACKEND      UpdateClusterFlavorRequestInstanceType
	REGIONSERVER UpdateClusterFlavorRequestInstanceType
	HMASTER      UpdateClusterFlavorRequestInstanceType
	SERVER       UpdateClusterFlavorRequestInstanceType
	ZOOKEEPER    UpdateClusterFlavorRequestInstanceType
}

func GetUpdateClusterFlavorRequestInstanceTypeEnum() UpdateClusterFlavorRequestInstanceTypeEnum {
	return UpdateClusterFlavorRequestInstanceTypeEnum{
		FRONTEND: UpdateClusterFlavorRequestInstanceType{
			value: "frontend",
		},
		BACKEND: UpdateClusterFlavorRequestInstanceType{
			value: "backend",
		},
		REGIONSERVER: UpdateClusterFlavorRequestInstanceType{
			value: "regionserver",
		},
		HMASTER: UpdateClusterFlavorRequestInstanceType{
			value: "hmaster",
		},
		SERVER: UpdateClusterFlavorRequestInstanceType{
			value: "server",
		},
		ZOOKEEPER: UpdateClusterFlavorRequestInstanceType{
			value: "zookeeper",
		},
	}
}

func (c UpdateClusterFlavorRequestInstanceType) Value() string {
	return c.value
}

func (c UpdateClusterFlavorRequestInstanceType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *UpdateClusterFlavorRequestInstanceType) UnmarshalJSON(b []byte) error {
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

type UpdateClusterFlavorRequestXLanguage struct {
	value string
}

type UpdateClusterFlavorRequestXLanguageEnum struct {
	ZH_CN UpdateClusterFlavorRequestXLanguage
	EN_US UpdateClusterFlavorRequestXLanguage
}

func GetUpdateClusterFlavorRequestXLanguageEnum() UpdateClusterFlavorRequestXLanguageEnum {
	return UpdateClusterFlavorRequestXLanguageEnum{
		ZH_CN: UpdateClusterFlavorRequestXLanguage{
			value: "zh-cn",
		},
		EN_US: UpdateClusterFlavorRequestXLanguage{
			value: "en-us",
		},
	}
}

func (c UpdateClusterFlavorRequestXLanguage) Value() string {
	return c.value
}

func (c UpdateClusterFlavorRequestXLanguage) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *UpdateClusterFlavorRequestXLanguage) UnmarshalJSON(b []byte) error {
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

type UpdateClusterFlavorRequestContentType struct {
	value string
}

type UpdateClusterFlavorRequestContentTypeEnum struct {
	APPLICATION_JSON UpdateClusterFlavorRequestContentType
}

func GetUpdateClusterFlavorRequestContentTypeEnum() UpdateClusterFlavorRequestContentTypeEnum {
	return UpdateClusterFlavorRequestContentTypeEnum{
		APPLICATION_JSON: UpdateClusterFlavorRequestContentType{
			value: "application/json",
		},
	}
}

func (c UpdateClusterFlavorRequestContentType) Value() string {
	return c.value
}

func (c UpdateClusterFlavorRequestContentType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *UpdateClusterFlavorRequestContentType) UnmarshalJSON(b []byte) error {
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
