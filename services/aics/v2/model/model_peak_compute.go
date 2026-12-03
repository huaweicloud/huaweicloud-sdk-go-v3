package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// PeakCompute NPU峰值算力信息
type PeakCompute struct {

	// **参数解释**: 算力精度类型，用于标识算力值的计算精度。 **取值范围**:  - FP64: 双精度浮点。 - FP32: 单精度浮点。 - FP16: 半精度浮点。 - BF16: Bfloat16。 - FP8: 8位浮点 (E4M3/E5M2)。 - INT8: 8位整型。 - INT4: 4位整型。
	Precision PeakComputePrecision `json:"precision"`

	// **参数解释**: 算力值，与精度和单位配合描述NPU的计算性能。 **取值范围**: 最小1，最大99999999。
	Value int64 `json:"value"`

	// **参数解释**: 算力单位，用于标识算力值的计量单位。 **取值范围**:  - TFLOPS: 每秒万亿次浮点运算。 - PFLOPS: 每秒千万亿次浮点运算。 - TOPS: 每秒万亿次运算。 - POPS: 每秒千万亿次运算。
	Unit PeakComputeUnit `json:"unit"`
}

func (o PeakCompute) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "PeakCompute struct{}"
	}

	return strings.Join([]string{"PeakCompute", string(data)}, " ")
}

type PeakComputePrecision struct {
	value string
}

type PeakComputePrecisionEnum struct {
	FP64 PeakComputePrecision
	FP32 PeakComputePrecision
	FP16 PeakComputePrecision
	BF16 PeakComputePrecision
	FP8  PeakComputePrecision
	INT8 PeakComputePrecision
	INT4 PeakComputePrecision
}

func GetPeakComputePrecisionEnum() PeakComputePrecisionEnum {
	return PeakComputePrecisionEnum{
		FP64: PeakComputePrecision{
			value: "FP64",
		},
		FP32: PeakComputePrecision{
			value: "FP32",
		},
		FP16: PeakComputePrecision{
			value: "FP16",
		},
		BF16: PeakComputePrecision{
			value: "BF16",
		},
		FP8: PeakComputePrecision{
			value: "FP8",
		},
		INT8: PeakComputePrecision{
			value: "INT8",
		},
		INT4: PeakComputePrecision{
			value: "INT4",
		},
	}
}

func (c PeakComputePrecision) Value() string {
	return c.value
}

func (c PeakComputePrecision) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *PeakComputePrecision) UnmarshalJSON(b []byte) error {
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

type PeakComputeUnit struct {
	value string
}

type PeakComputeUnitEnum struct {
	TFLOPS PeakComputeUnit
	PFLOPS PeakComputeUnit
	TOPS   PeakComputeUnit
	POPS   PeakComputeUnit
}

func GetPeakComputeUnitEnum() PeakComputeUnitEnum {
	return PeakComputeUnitEnum{
		TFLOPS: PeakComputeUnit{
			value: "TFLOPS",
		},
		PFLOPS: PeakComputeUnit{
			value: "PFLOPS",
		},
		TOPS: PeakComputeUnit{
			value: "TOPS",
		},
		POPS: PeakComputeUnit{
			value: "POPS",
		},
	}
}

func (c PeakComputeUnit) Value() string {
	return c.value
}

func (c PeakComputeUnit) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *PeakComputeUnit) UnmarshalJSON(b []byte) error {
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
