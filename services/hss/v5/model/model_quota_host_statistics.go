package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

type QuotaHostStatistics struct {

	// **参数解释**: 配额版本 **取值范围**: - hss.version.basic：基础版 - hss.version.advanced：专业版 - hss.version.enterprise：企业版 - hss.version.premium：旗舰版 - hss.version.container.enterprise：容器版 - hss.version.wtp：网页防篡改版 - hss.version.container.wtp：容器网页防篡改版
	Version *QuotaHostStatisticsVersion `json:"version,omitempty"`

	// **参数解释**: 总数 **取值范围**: 最小值0，最大值2147483647
	TotalNum *int32 `json:"total_num,omitempty"`

	// **参数解释**: 即将过期数量 **取值范围**: 最小值0，最大值2147483647
	AboutToExpireNum *int32 `json:"about_to_expire_num,omitempty"`

	// **参数解释**: 空闲数量 **取值范围**: 最小值0，最大值2147483647
	IdleNum *int32 `json:"idle_num,omitempty"`

	// **参数解释**: 防护主机数量。 **取值范围**: 最小值1，最大值2000000
	HostNum *int32 `json:"host_num,omitempty"`
}

func (o QuotaHostStatistics) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "QuotaHostStatistics struct{}"
	}

	return strings.Join([]string{"QuotaHostStatistics", string(data)}, " ")
}

type QuotaHostStatisticsVersion struct {
	value string
}

type QuotaHostStatisticsVersionEnum struct {
	HSS_VERSION_BASIC                QuotaHostStatisticsVersion
	HSS_VERSION_ADVANCED             QuotaHostStatisticsVersion
	HSS_VERSION_ENTERPRISE           QuotaHostStatisticsVersion
	HSS_VERSION_PREMIUM              QuotaHostStatisticsVersion
	HSS_VERSION_CONTAINER_ENTERPRISE QuotaHostStatisticsVersion
	HSS_VERSION_WTP                  QuotaHostStatisticsVersion
	HSS_VERSION_CONTAINER_WTP        QuotaHostStatisticsVersion
}

func GetQuotaHostStatisticsVersionEnum() QuotaHostStatisticsVersionEnum {
	return QuotaHostStatisticsVersionEnum{
		HSS_VERSION_BASIC: QuotaHostStatisticsVersion{
			value: "hss.version.basic",
		},
		HSS_VERSION_ADVANCED: QuotaHostStatisticsVersion{
			value: "hss.version.advanced",
		},
		HSS_VERSION_ENTERPRISE: QuotaHostStatisticsVersion{
			value: "hss.version.enterprise",
		},
		HSS_VERSION_PREMIUM: QuotaHostStatisticsVersion{
			value: "hss.version.premium",
		},
		HSS_VERSION_CONTAINER_ENTERPRISE: QuotaHostStatisticsVersion{
			value: "hss.version.container.enterprise",
		},
		HSS_VERSION_WTP: QuotaHostStatisticsVersion{
			value: "hss.version.wtp",
		},
		HSS_VERSION_CONTAINER_WTP: QuotaHostStatisticsVersion{
			value: "hss.version.container.wtp",
		},
	}
}

func (c QuotaHostStatisticsVersion) Value() string {
	return c.value
}

func (c QuotaHostStatisticsVersion) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *QuotaHostStatisticsVersion) UnmarshalJSON(b []byte) error {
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
