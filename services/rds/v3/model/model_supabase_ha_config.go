package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// SupabaseHaConfig PG实例主备配置。
type SupabaseHaConfig struct {

	// PG实例部署模式。主备应用建议新建Ha模式实例。
	Mode SupabaseHaConfigMode `json:"mode"`

	// 主备复制模式。
	ReplicationMode *SupabaseHaConfigReplicationMode `json:"replication_mode,omitempty"`
}

func (o SupabaseHaConfig) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SupabaseHaConfig struct{}"
	}

	return strings.Join([]string{"SupabaseHaConfig", string(data)}, " ")
}

type SupabaseHaConfigMode struct {
	value string
}

type SupabaseHaConfigModeEnum struct {
	SINGLE SupabaseHaConfigMode
	HA     SupabaseHaConfigMode
}

func GetSupabaseHaConfigModeEnum() SupabaseHaConfigModeEnum {
	return SupabaseHaConfigModeEnum{
		SINGLE: SupabaseHaConfigMode{
			value: "Single",
		},
		HA: SupabaseHaConfigMode{
			value: "Ha",
		},
	}
}

func (c SupabaseHaConfigMode) Value() string {
	return c.value
}

func (c SupabaseHaConfigMode) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *SupabaseHaConfigMode) UnmarshalJSON(b []byte) error {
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

type SupabaseHaConfigReplicationMode struct {
	value string
}

type SupabaseHaConfigReplicationModeEnum struct {
	ASYNC SupabaseHaConfigReplicationMode
	SYNC  SupabaseHaConfigReplicationMode
}

func GetSupabaseHaConfigReplicationModeEnum() SupabaseHaConfigReplicationModeEnum {
	return SupabaseHaConfigReplicationModeEnum{
		ASYNC: SupabaseHaConfigReplicationMode{
			value: "async",
		},
		SYNC: SupabaseHaConfigReplicationMode{
			value: "sync",
		},
	}
}

func (c SupabaseHaConfigReplicationMode) Value() string {
	return c.value
}

func (c SupabaseHaConfigReplicationMode) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *SupabaseHaConfigReplicationMode) UnmarshalJSON(b []byte) error {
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
