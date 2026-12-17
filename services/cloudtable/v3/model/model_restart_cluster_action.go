package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// RestartClusterAction **参数解释**：重启动作对象。 **约束限制**：可选。不传或传空对象时按全量重启处理。 **取值范围**：对象，可为空对象，也可携带重启方式与目标节点类型。 **默认取值**：不涉及，未传入时按全量重启。
type RestartClusterAction struct {

	// **参数解释**：重启方式。 **约束限制**：可选。full_restart 一次性重启集群全部节点，期间集群不可用； rolling_restart 逐个重启 instance_type 指定类型的节点，重启期间其余节点继续提供读写。 各引擎支持情况：hbase、doris、starrocks、clickhouse 均支持 rolling_restart（注意与规格变更接口不同， - 规格变更时 clickhouse 不支持滚动重启）。 **取值范围**：full_restart（全量重启）、rolling_restart（滚动重启）。 **默认取值**：full_restart。
	RestartMode *RestartClusterActionRestartMode `json:"restart_mode,omitempty"`

	// **参数解释**：滚动重启的目标节点类型，只重启该类型的节点，不涉及其他类型。 **约束限制**：restart_mode 为 rolling_restart 时必填；为 full_restart 或不传时该字段被忽略。 **取值范围**：hbase 为 hmaster、regionserver；doris 与 starrocks 为 frontend、backend； clickhouse 为 server、zookeeper。 **默认取值**：不涉及。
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
