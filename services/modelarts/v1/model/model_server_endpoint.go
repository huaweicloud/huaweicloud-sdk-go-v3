package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ServerEndpoint 通过SSH远程接入Lite Server实例时需要的相关配置。
type ServerEndpoint struct {

	// **参数解释**：访问Lite Server的途径。 **取值范围**：枚举类型，取值如下： - SSH：可以通过SSH协议远程连接Lite Server。
	Service *ServerEndpointService `json:"service,omitempty"`

	// **参数解释**：实例的访问URI，格式为私有IP地址。 **取值范围**：不涉及。
	Uri *string `json:"uri,omitempty"`

	// **参数解释**：SSH密钥对名称列表，允许设置多个密钥对实现同时对SSH实例的访问。 **取值范围**：不涉及。
	KeyPairNames *[]string `json:"key_pair_names,omitempty"`

	// **参数解释**：通过应用专属URL直接打开应用进入远程开发模式 **取值范围**：不涉及。
	Extensions map[string]string `json:"extensions,omitempty"`
}

func (o ServerEndpoint) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ServerEndpoint struct{}"
	}

	return strings.Join([]string{"ServerEndpoint", string(data)}, " ")
}

type ServerEndpointService struct {
	value string
}

type ServerEndpointServiceEnum struct {
	SSH ServerEndpointService
}

func GetServerEndpointServiceEnum() ServerEndpointServiceEnum {
	return ServerEndpointServiceEnum{
		SSH: ServerEndpointService{
			value: "SSH",
		},
	}
}

func (c ServerEndpointService) Value() string {
	return c.value
}

func (c ServerEndpointService) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ServerEndpointService) UnmarshalJSON(b []byte) error {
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
