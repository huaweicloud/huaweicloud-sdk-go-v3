package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// DomainType **参数解释**： 领域类型。 **约束限制**： 不涉及 **取值范围**： * production-planning：生产计划 * sequence-planning：生产排程 * vrp：运输计划 * optverse：通用数学规划 **默认取值**： optverse
type DomainType struct {
	value string
}

type DomainTypeEnum struct {
	PRODUCTION_PLANNING DomainType
	SEQUENCE_PLANNING   DomainType
	VRP                 DomainType
	OPTVERSE            DomainType
}

func GetDomainTypeEnum() DomainTypeEnum {
	return DomainTypeEnum{
		PRODUCTION_PLANNING: DomainType{
			value: "production-planning",
		},
		SEQUENCE_PLANNING: DomainType{
			value: "sequence-planning",
		},
		VRP: DomainType{
			value: "vrp",
		},
		OPTVERSE: DomainType{
			value: "optverse",
		},
	}
}

func (c DomainType) Value() string {
	return c.value
}

func (c DomainType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *DomainType) UnmarshalJSON(b []byte) error {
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
