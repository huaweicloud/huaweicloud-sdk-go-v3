package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ProviderResourceInfo **参数解释** : 底层资源信息。 **取值范围** : 不涉及。
type ProviderResourceInfo struct {

	// **参数解释**: 节点服务器类型。 **取值范围**:  - ECS：云服务器。
	InstanceType *ProviderResourceInfoInstanceType `json:"instance_type,omitempty"`

	// **参数解释** : 服务器所属的HPS对应的ECS资源ID。 **取值范围** : 不涉及。
	InstanceId *string `json:"instance_id,omitempty"`
}

func (o ProviderResourceInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ProviderResourceInfo struct{}"
	}

	return strings.Join([]string{"ProviderResourceInfo", string(data)}, " ")
}

type ProviderResourceInfoInstanceType struct {
	value string
}

type ProviderResourceInfoInstanceTypeEnum struct {
	ECS ProviderResourceInfoInstanceType
}

func GetProviderResourceInfoInstanceTypeEnum() ProviderResourceInfoInstanceTypeEnum {
	return ProviderResourceInfoInstanceTypeEnum{
		ECS: ProviderResourceInfoInstanceType{
			value: "ECS",
		},
	}
}

func (c ProviderResourceInfoInstanceType) Value() string {
	return c.value
}

func (c ProviderResourceInfoInstanceType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ProviderResourceInfoInstanceType) UnmarshalJSON(b []byte) error {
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
