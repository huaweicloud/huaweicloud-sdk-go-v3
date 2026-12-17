package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ShowMetricDisplayConfigResponse Response Object
type ShowMetricDisplayConfigResponse struct {

	// **参数解释** 指标数据是否存储在当前区域。 **取值范围** - local：指标数据存储在当前区域。 - remote：指标数据存储不在当前区域[，请前往新加坡查看指标数据](tag:hk)。 - none：未对接CES,无相关数据。
	StorageRegion  *ShowMetricDisplayConfigResponseStorageRegion `json:"storage_region,omitempty"`
	HttpStatusCode int                                           `json:"-"`
}

func (o ShowMetricDisplayConfigResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowMetricDisplayConfigResponse struct{}"
	}

	return strings.Join([]string{"ShowMetricDisplayConfigResponse", string(data)}, " ")
}

type ShowMetricDisplayConfigResponseStorageRegion struct {
	value string
}

type ShowMetricDisplayConfigResponseStorageRegionEnum struct {
	LOCAL  ShowMetricDisplayConfigResponseStorageRegion
	REMOTE ShowMetricDisplayConfigResponseStorageRegion
	NONE   ShowMetricDisplayConfigResponseStorageRegion
}

func GetShowMetricDisplayConfigResponseStorageRegionEnum() ShowMetricDisplayConfigResponseStorageRegionEnum {
	return ShowMetricDisplayConfigResponseStorageRegionEnum{
		LOCAL: ShowMetricDisplayConfigResponseStorageRegion{
			value: "local",
		},
		REMOTE: ShowMetricDisplayConfigResponseStorageRegion{
			value: "remote",
		},
		NONE: ShowMetricDisplayConfigResponseStorageRegion{
			value: "none",
		},
	}
}

func (c ShowMetricDisplayConfigResponseStorageRegion) Value() string {
	return c.value
}

func (c ShowMetricDisplayConfigResponseStorageRegion) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowMetricDisplayConfigResponseStorageRegion) UnmarshalJSON(b []byte) error {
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
