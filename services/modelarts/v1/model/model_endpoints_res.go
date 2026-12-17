package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// EndpointsRes Jupyter、Code-Server、本地IDE（如VS Code）或通过SSH远程接入Notebook实例时需要的相关配置。
type EndpointsRes struct {

	// **参数解释**：访问Notebook的途径。 **取值范围**：枚举类型，取值如下： - NOTEBOOK：可以通过https协议访问Notebook。 - SSH：可以通过SSH协议远程连接Notebook。
	DevService *string `json:"dev_service,omitempty"`

	// **参数解释**：SSH密钥对名称列表，允许设置多个密钥对实现同时对SSH实例的访问。 **取值范围**：不涉及。
	KeyPairNames *[]string `json:"key_pair_names,omitempty"`

	// **参数解释**：访问Notebook的途径。 **取值范围**：枚举类型，取值如下： - SSH：可以通过SSH协议远程连接Notebook。 - NOTEBOOK：可以通过Jupyter方式接入Notebook。（创建接口不返回） - CODE_SERVER：可以通过Code-Server方式接入Notebook。（创建接口不返回）
	Service *EndpointsResService `json:"service,omitempty"`

	// **参数解释**：实例私有IP地址。 **取值范围**：不涉及。
	Uri *string `json:"uri,omitempty"`

	// **参数解释**：返回Jupyter或Code-Server使用的版本号 **取值范围**：不涉及。
	Version *string `json:"version,omitempty"`

	// **参数解释**：通过应用专属URL直接打开应用进入远程开发模式 **取值范围**：不涉及。
	Extensions map[string]string `json:"extensions,omitempty"`

	// **参数解释**：允许通过SSH协议访问Notebook的公网IP地址白名单列表，默认都可以访问。当配置指定IP后，则仅允许IP所在的客户端实现对Notebook的访问。 **取值范围**：不涉及。
	AllowedAccessIps *[]string `json:"allowed_access_ips,omitempty"`
}

func (o EndpointsRes) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "EndpointsRes struct{}"
	}

	return strings.Join([]string{"EndpointsRes", string(data)}, " ")
}

type EndpointsResService struct {
	value string
}

type EndpointsResServiceEnum struct {
	NOTEBOOK    EndpointsResService
	SSH         EndpointsResService
	CODE_SERVER EndpointsResService
}

func GetEndpointsResServiceEnum() EndpointsResServiceEnum {
	return EndpointsResServiceEnum{
		NOTEBOOK: EndpointsResService{
			value: "NOTEBOOK",
		},
		SSH: EndpointsResService{
			value: "SSH",
		},
		CODE_SERVER: EndpointsResService{
			value: "CODE_SERVER",
		},
	}
}

func (c EndpointsResService) Value() string {
	return c.value
}

func (c EndpointsResService) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *EndpointsResService) UnmarshalJSON(b []byte) error {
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
