package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// UpgradeEndpointServiceRequestBody 升级终端节点服务接口请求结构体
type UpgradeEndpointServiceRequestBody struct {

	// 请求动作，取值：upgrade - 升级；rollback - 升级回滚。
	Action UpgradeEndpointServiceRequestBodyAction `json:"action"`

	// 升级后是否开启多后端服务模式，开启后EPS不支持端口映射功能。 false, 关闭，默认。 true, 打开。 说明： 如需使用“多后端服务模式”功能，请提交工单申请开通使用。
	EnableMultiServer *bool `json:"enable_multi_server,omitempty"`
}

func (o UpgradeEndpointServiceRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpgradeEndpointServiceRequestBody struct{}"
	}

	return strings.Join([]string{"UpgradeEndpointServiceRequestBody", string(data)}, " ")
}

type UpgradeEndpointServiceRequestBodyAction struct {
	value string
}

type UpgradeEndpointServiceRequestBodyActionEnum struct {
	UPGRADE  UpgradeEndpointServiceRequestBodyAction
	ROLLBACK UpgradeEndpointServiceRequestBodyAction
}

func GetUpgradeEndpointServiceRequestBodyActionEnum() UpgradeEndpointServiceRequestBodyActionEnum {
	return UpgradeEndpointServiceRequestBodyActionEnum{
		UPGRADE: UpgradeEndpointServiceRequestBodyAction{
			value: "upgrade",
		},
		ROLLBACK: UpgradeEndpointServiceRequestBodyAction{
			value: "rollback",
		},
	}
}

func (c UpgradeEndpointServiceRequestBodyAction) Value() string {
	return c.value
}

func (c UpgradeEndpointServiceRequestBodyAction) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *UpgradeEndpointServiceRequestBodyAction) UnmarshalJSON(b []byte) error {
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
