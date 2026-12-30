package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// RestartClusterAction **参数解释**：重启动作对象。 **约束限制**：不涉及 **取值范围**：不涉及 **默认取值**：不涉及
type RestartClusterAction struct {

	// **参数解释**：重启方式。 **约束限制**：不涉及 **取值范围**： - full_restart：全量重启 - rolling_restart：滚动重启  **默认取值**：full_restart
	RestartMode *RestartClusterActionRestartMode `json:"restart_mode,omitempty"`

	// **参数解释**：滚动重启的目标节点类型，只重启该类型的节点，不涉及其他类型。 **约束限制**：restart_mode为rolling_restart时必填，为full_restart或不传时该字段被忽略。 **取值范围**：hbase滚动重启的节点类型为hmaster、regionserverdoris滚动重启的节点类型为frontend、backendstarrocks滚动重启的节点类型为frontend、backendclickhouse滚动重启的节点类型为server、zookeeper **默认取值**：不涉及
	InstanceType *RestartClusterActionInstanceType `json:"instance_type,omitempty"`
}

func (o RestartClusterAction) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "RestartClusterAction struct{}"
	}

	return strings.Join([]string{"RestartClusterAction", string(data)}, " ")
}

type RestartClusterActionRestartMode struct {
	value string
}

type RestartClusterActionRestartModeEnum struct {
	FULL_RESTART    RestartClusterActionRestartMode
	ROLLING_RESTART RestartClusterActionRestartMode
}

func GetRestartClusterActionRestartModeEnum() RestartClusterActionRestartModeEnum {
	return RestartClusterActionRestartModeEnum{
		FULL_RESTART: RestartClusterActionRestartMode{
			value: "full_restart",
		},
		ROLLING_RESTART: RestartClusterActionRestartMode{
			value: "rolling_restart",
		},
	}
}

func (c RestartClusterActionRestartMode) Value() string {
	return c.value
}

func (c RestartClusterActionRestartMode) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *RestartClusterActionRestartMode) UnmarshalJSON(b []byte) error {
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

type RestartClusterActionInstanceType struct {
	value string
}

type RestartClusterActionInstanceTypeEnum struct {
	HMASTER      RestartClusterActionInstanceType
	REGIONSERVER RestartClusterActionInstanceType
	FRONTEND     RestartClusterActionInstanceType
	BACKEND      RestartClusterActionInstanceType
	SERVER       RestartClusterActionInstanceType
	ZOOKEEPER    RestartClusterActionInstanceType
}

func GetRestartClusterActionInstanceTypeEnum() RestartClusterActionInstanceTypeEnum {
	return RestartClusterActionInstanceTypeEnum{
		HMASTER: RestartClusterActionInstanceType{
			value: "hmaster",
		},
		REGIONSERVER: RestartClusterActionInstanceType{
			value: "regionserver",
		},
		FRONTEND: RestartClusterActionInstanceType{
			value: "frontend",
		},
		BACKEND: RestartClusterActionInstanceType{
			value: "backend",
		},
		SERVER: RestartClusterActionInstanceType{
			value: "server",
		},
		ZOOKEEPER: RestartClusterActionInstanceType{
			value: "zookeeper",
		},
	}
}

func (c RestartClusterActionInstanceType) Value() string {
	return c.value
}

func (c RestartClusterActionInstanceType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *RestartClusterActionInstanceType) UnmarshalJSON(b []byte) error {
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
