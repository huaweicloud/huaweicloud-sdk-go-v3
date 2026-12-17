package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ShowSupabaseApplicationResponse Response Object
type ShowSupabaseApplicationResponse struct {
	Id *string `json:"id,omitempty"`

	Name *string `json:"name,omitempty"`

	// 部署模式。Single为单机，Ha为主备。
	Mode *ShowSupabaseApplicationResponseMode `json:"mode,omitempty"`

	// 运行状态。
	Status *string `json:"status,omitempty"`

	EnableSsl *bool `json:"enable_ssl,omitempty"`

	CertId *string `json:"cert_id,omitempty"`

	SecurityGroupId *string `json:"security_group_id,omitempty"`

	StorageComponent *SupabaseStorageComponentInfo `json:"storage_component,omitempty"`

	ManagedInstance *SupabaseManagedInstanceInfo `json:"managed_instance,omitempty"`

	UpdatedTime    *int64 `json:"updated_time,omitempty"`
	HttpStatusCode int    `json:"-"`
}

func (o ShowSupabaseApplicationResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowSupabaseApplicationResponse struct{}"
	}

	return strings.Join([]string{"ShowSupabaseApplicationResponse", string(data)}, " ")
}

type ShowSupabaseApplicationResponseMode struct {
	value string
}

type ShowSupabaseApplicationResponseModeEnum struct {
	SINGLE ShowSupabaseApplicationResponseMode
	HA     ShowSupabaseApplicationResponseMode
}

func GetShowSupabaseApplicationResponseModeEnum() ShowSupabaseApplicationResponseModeEnum {
	return ShowSupabaseApplicationResponseModeEnum{
		SINGLE: ShowSupabaseApplicationResponseMode{
			value: "Single",
		},
		HA: ShowSupabaseApplicationResponseMode{
			value: "Ha",
		},
	}
}

func (c ShowSupabaseApplicationResponseMode) Value() string {
	return c.value
}

func (c ShowSupabaseApplicationResponseMode) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowSupabaseApplicationResponseMode) UnmarshalJSON(b []byte) error {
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
