package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// UpdateCloudConnection 更新云连接实例的详细信息。
type UpdateCloudConnection struct {

	// 实例名称。
	Name *string `json:"name,omitempty"`

	// 实例描述。不支持 <>。
	Description *string `json:"description,omitempty"`

	// - 参数解释：云连接实例的同步标签，用于标识需要同步的资源类型。 - 约束限制：不涉及。 - 取值范围：   - gcb: 同步全域互联带宽 - 默认取值：无。
	SyncTag *[]UpdateCloudConnectionSyncTag `json:"sync_tag,omitempty"`
}

func (o UpdateCloudConnection) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateCloudConnection struct{}"
	}

	return strings.Join([]string{"UpdateCloudConnection", string(data)}, " ")
}

type UpdateCloudConnectionSyncTag struct {
	value string
}

type UpdateCloudConnectionSyncTagEnum struct {
	GCB UpdateCloudConnectionSyncTag
}

func GetUpdateCloudConnectionSyncTagEnum() UpdateCloudConnectionSyncTagEnum {
	return UpdateCloudConnectionSyncTagEnum{
		GCB: UpdateCloudConnectionSyncTag{
			value: "gcb",
		},
	}
}

func (c UpdateCloudConnectionSyncTag) Value() string {
	return c.value
}

func (c UpdateCloudConnectionSyncTag) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *UpdateCloudConnectionSyncTag) UnmarshalJSON(b []byte) error {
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
