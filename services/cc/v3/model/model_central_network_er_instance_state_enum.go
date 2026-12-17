package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// CentralNetworkErInstanceStateEnum 中心网络ER实例状态，有效值： - AVAILABLE: 可用 - CREATING: 创建中 - UPDATING: 更新中 - DELETING: 删除中 - RECOVERING: 恢复中 - FAILED: 失败 - DELETED: 已删除
type CentralNetworkErInstanceStateEnum struct {
	value string
}

type CentralNetworkErInstanceStateEnumEnum struct {
	AVAILABLE  CentralNetworkErInstanceStateEnum
	CREATING   CentralNetworkErInstanceStateEnum
	UPDATING   CentralNetworkErInstanceStateEnum
	DELETING   CentralNetworkErInstanceStateEnum
	RECOVERING CentralNetworkErInstanceStateEnum
	FAILED     CentralNetworkErInstanceStateEnum
	DELETED    CentralNetworkErInstanceStateEnum
}

func GetCentralNetworkErInstanceStateEnumEnum() CentralNetworkErInstanceStateEnumEnum {
	return CentralNetworkErInstanceStateEnumEnum{
		AVAILABLE: CentralNetworkErInstanceStateEnum{
			value: "AVAILABLE",
		},
		CREATING: CentralNetworkErInstanceStateEnum{
			value: "CREATING",
		},
		UPDATING: CentralNetworkErInstanceStateEnum{
			value: "UPDATING",
		},
		DELETING: CentralNetworkErInstanceStateEnum{
			value: "DELETING",
		},
		RECOVERING: CentralNetworkErInstanceStateEnum{
			value: "RECOVERING",
		},
		FAILED: CentralNetworkErInstanceStateEnum{
			value: "FAILED",
		},
		DELETED: CentralNetworkErInstanceStateEnum{
			value: "DELETED",
		},
	}
}

func (c CentralNetworkErInstanceStateEnum) Value() string {
	return c.value
}

func (c CentralNetworkErInstanceStateEnum) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CentralNetworkErInstanceStateEnum) UnmarshalJSON(b []byte) error {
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
