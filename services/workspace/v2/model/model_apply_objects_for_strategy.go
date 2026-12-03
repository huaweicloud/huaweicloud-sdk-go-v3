package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ApplyObjectsForStrategy 辅助认证策略应用的用户/用户组信息。
type ApplyObjectsForStrategy struct {

	// 绑定对象类型枚举。 - USER：用户 - USER_GROUP：用户组 - ALL: 全部用户
	ObjectType ApplyObjectsForStrategyObjectType `json:"object_type"`

	// 用户/用户组id。
	ObjectId string `json:"object_id"`

	// 用户/用户组名称。
	ObjectName string `json:"object_name"`

	// 生效类型 - INCLUDE 白名单 - EXCLUDE 黑名单
	EffectType *ApplyObjectsForStrategyEffectType `json:"effect_type,omitempty"`

	// 策略ID
	ConfigId *string `json:"config_id,omitempty"`
}

func (o ApplyObjectsForStrategy) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ApplyObjectsForStrategy struct{}"
	}

	return strings.Join([]string{"ApplyObjectsForStrategy", string(data)}, " ")
}

type ApplyObjectsForStrategyObjectType struct {
	value string
}

type ApplyObjectsForStrategyObjectTypeEnum struct {
	USER       ApplyObjectsForStrategyObjectType
	USER_GROUP ApplyObjectsForStrategyObjectType
	ALL        ApplyObjectsForStrategyObjectType
}

func GetApplyObjectsForStrategyObjectTypeEnum() ApplyObjectsForStrategyObjectTypeEnum {
	return ApplyObjectsForStrategyObjectTypeEnum{
		USER: ApplyObjectsForStrategyObjectType{
			value: "USER",
		},
		USER_GROUP: ApplyObjectsForStrategyObjectType{
			value: "USER_GROUP",
		},
		ALL: ApplyObjectsForStrategyObjectType{
			value: "ALL",
		},
	}
}

func (c ApplyObjectsForStrategyObjectType) Value() string {
	return c.value
}

func (c ApplyObjectsForStrategyObjectType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ApplyObjectsForStrategyObjectType) UnmarshalJSON(b []byte) error {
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

type ApplyObjectsForStrategyEffectType struct {
	value string
}

type ApplyObjectsForStrategyEffectTypeEnum struct {
	INCLUDE ApplyObjectsForStrategyEffectType
	EXCLUDE ApplyObjectsForStrategyEffectType
}

func GetApplyObjectsForStrategyEffectTypeEnum() ApplyObjectsForStrategyEffectTypeEnum {
	return ApplyObjectsForStrategyEffectTypeEnum{
		INCLUDE: ApplyObjectsForStrategyEffectType{
			value: "INCLUDE",
		},
		EXCLUDE: ApplyObjectsForStrategyEffectType{
			value: "EXCLUDE",
		},
	}
}

func (c ApplyObjectsForStrategyEffectType) Value() string {
	return c.value
}

func (c ApplyObjectsForStrategyEffectType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ApplyObjectsForStrategyEffectType) UnmarshalJSON(b []byte) error {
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
