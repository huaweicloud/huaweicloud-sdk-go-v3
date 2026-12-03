package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// AuthAssistEnum 认证类型。 NONE：无辅助认证类型 OTP：OTP辅助认证 HMFA：硬件MFA辅助认证 RADIUS_GATEWAY：一步法RADIUS辅助认证 RADIUS：RADIUS辅助认证 SMS_MFA：短信MFA辅助认证
type AuthAssistEnum struct {
	value string
}

type AuthAssistEnumEnum struct {
	OTP            AuthAssistEnum
	RADIUS_GATEWAY AuthAssistEnum
	RADIUS         AuthAssistEnum
	SMS_MFA        AuthAssistEnum
}

func GetAuthAssistEnumEnum() AuthAssistEnumEnum {
	return AuthAssistEnumEnum{
		OTP: AuthAssistEnum{
			value: "OTP",
		},
		RADIUS_GATEWAY: AuthAssistEnum{
			value: "RADIUS_GATEWAY",
		},
		RADIUS: AuthAssistEnum{
			value: "RADIUS",
		},
		SMS_MFA: AuthAssistEnum{
			value: "SMS_MFA",
		},
	}
}

func (c AuthAssistEnum) Value() string {
	return c.value
}

func (c AuthAssistEnum) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *AuthAssistEnum) UnmarshalJSON(b []byte) error {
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
