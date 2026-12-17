package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// UpdateClusterFlavorRequestBody 变更后的规格
type UpdateClusterFlavorRequestBody struct {

	// **参数解释**：变更后的节点规格，例如 8U32G。 **约束限制**：必填，不允许空白；须为当前引擎支持的规格，非法取值返回错误。 **取值范围**：长度 1-255，只允许字母和数字。 **默认取值**：不涉及。
	TargetFlavor string `json:"target_flavor"`

	// **参数解释**：规格变更完成后的重启方式。 **约束限制**：可选，不传等价于 full_restart。 各引擎支持情况：clickhouse 仅支持 full_restart，传 rolling_restart 返回 CloudTable.0001， 错误信息中会指明当前引擎不支持滚动规格变更，建议改用 full_restart 或省略本字段； doris、hbase、starrocks 支持 rolling_restart。 使用 rolling_restart 时还受以下限制：存算分离模式（compute_storage_mode 为 cloud）不支持，返回 CloudTable.0001， 错误信息中会指明存算分离模式不支持滚动规格变更； starrocks 需项目级滚动规格变更开关已开启，节点数不满足滚动要求时返回 CloudTable.4439；hbase 的 hmaster 备节点不参与规格变更。 **取值范围**：full_restart（一次性重启集群全部节点）、rolling_restart（逐节点重启，重启期间其余节点继续对外提供服务）。 **默认取值**：full_restart。
	RestartMode *UpdateClusterFlavorRequestBodyRestartMode `json:"restart_mode,omitempty"`
}

func (o UpdateClusterFlavorRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateClusterFlavorRequestBody struct{}"
	}

	return strings.Join([]string{"UpdateClusterFlavorRequestBody", string(data)}, " ")
}

type UpdateClusterFlavorRequestBodyRestartMode struct {
	value string
}

type UpdateClusterFlavorRequestBodyRestartModeEnum struct {
	ROLLING_RESTART UpdateClusterFlavorRequestBodyRestartMode
	FULL_RESTART    UpdateClusterFlavorRequestBodyRestartMode
}

func GetUpdateClusterFlavorRequestBodyRestartModeEnum() UpdateClusterFlavorRequestBodyRestartModeEnum {
	return UpdateClusterFlavorRequestBodyRestartModeEnum{
		ROLLING_RESTART: UpdateClusterFlavorRequestBodyRestartMode{
			value: "rolling_restart",
		},
		FULL_RESTART: UpdateClusterFlavorRequestBodyRestartMode{
			value: "full_restart",
		},
	}
}

func (c UpdateClusterFlavorRequestBodyRestartMode) Value() string {
	return c.value
}

func (c UpdateClusterFlavorRequestBodyRestartMode) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *UpdateClusterFlavorRequestBodyRestartMode) UnmarshalJSON(b []byte) error {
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
