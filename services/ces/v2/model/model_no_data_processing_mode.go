package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// NoDataProcessingMode **参数解释**： 指标无数据上报时无数据处理方法（替代原参数ignore_insufficient_data）。 **取值范围**： 枚举值 - NO_ACTION：不产生无数据告警 - SEND_NO_DATA_ALARM：产生无数据告警 - RECOVER_ALARM：视为恢复
type NoDataProcessingMode struct {
	value string
}

type NoDataProcessingModeEnum struct {
	NO_ACTION          NoDataProcessingMode
	SEND_NO_DATA_ALARM NoDataProcessingMode
	RECOVER_ALARM      NoDataProcessingMode
}

func GetNoDataProcessingModeEnum() NoDataProcessingModeEnum {
	return NoDataProcessingModeEnum{
		NO_ACTION: NoDataProcessingMode{
			value: "NO_ACTION",
		},
		SEND_NO_DATA_ALARM: NoDataProcessingMode{
			value: "SEND_NO_DATA_ALARM",
		},
		RECOVER_ALARM: NoDataProcessingMode{
			value: "RECOVER_ALARM",
		},
	}
}

func (c NoDataProcessingMode) Value() string {
	return c.value
}

func (c NoDataProcessingMode) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *NoDataProcessingMode) UnmarshalJSON(b []byte) error {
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
