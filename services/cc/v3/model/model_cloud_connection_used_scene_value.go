package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

type CloudConnectionUsedSceneValue struct {

	// - 参数解释：云连接实例的使用场景，用于标识云连接实例主要服务的业务类型。 - 约束限制：不涉及。 - 取值范围：   - vpc: 虚拟私有云，用于连接VPC网络，实现跨区域VPC互联   - er: 企业路由器 - 默认取值：vpc。
	UsedScene *CloudConnectionUsedSceneValueUsedScene `json:"used_scene,omitempty"`
}

func (o CloudConnectionUsedSceneValue) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CloudConnectionUsedSceneValue struct{}"
	}

	return strings.Join([]string{"CloudConnectionUsedSceneValue", string(data)}, " ")
}

type CloudConnectionUsedSceneValueUsedScene struct {
	value string
}

type CloudConnectionUsedSceneValueUsedSceneEnum struct {
	VPC CloudConnectionUsedSceneValueUsedScene
	ER  CloudConnectionUsedSceneValueUsedScene
}

func GetCloudConnectionUsedSceneValueUsedSceneEnum() CloudConnectionUsedSceneValueUsedSceneEnum {
	return CloudConnectionUsedSceneValueUsedSceneEnum{
		VPC: CloudConnectionUsedSceneValueUsedScene{
			value: "vpc",
		},
		ER: CloudConnectionUsedSceneValueUsedScene{
			value: "er",
		},
	}
}

func (c CloudConnectionUsedSceneValueUsedScene) Value() string {
	return c.value
}

func (c CloudConnectionUsedSceneValueUsedScene) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CloudConnectionUsedSceneValueUsedScene) UnmarshalJSON(b []byte) error {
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
