package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ListSimpleTopNDimsRequest Request Object
type ListSimpleTopNDimsRequest struct {

	// **参数解释**： 命名空间。 **约束限制**： 不涉及 **取值范围**： - SYS.NAT：NAT网关 - SYS.DCAAS：云专线 **默认取值**： 不涉及
	Namespace ListSimpleTopNDimsRequestNamespace `json:"namespace"`

	// **参数解释**： 资源的监控指标ID。 NAT网关指标ID请参见：[[NAT网关监控指标说明](https://support.huaweicloud.com/usermanual-natgateway/nat_ces_0002.html)](tag:hc)[[NAT网关监控指标说明](https://support.huaweicloud.com/intl/zh-cn/usermanual-natgateway/nat_ces_0002.html)](tag:hk)[《NAT网关用户指南》中“NAT网关监控指标说明”章节](tag:ax)。 云专线的指标ID请参见：[[支持的基础监控指标](https://support.huaweicloud.com/usermanual-dc/dc_04_0802.html)](tag:hc)[[支持的基础监控指标](https://support.huaweicloud.com/intl/zh-cn/usermanual-dc/dc_04_0802.html)](tag:hk)[《云专线用户指南》中“支持的基础监控指标”章节](tag:ax)。 **约束限制**： 不涉及 **取值范围**： NAT网关与云专线支持的指标ID。 **默认取值**： 不涉及
	MetricName string `json:"metric_name"`

	// **参数解释**： 资源所属维度，多维度逗号分隔，格式为dimName1:dimValue1,dimName2:dimValue2, 如nat_gateway_id:6f3c6f91-4b24-4e1b-b7d1-a94ac1cb011d。 NAT网关支持的维度请参见：[[NAT网关监控指标说明](https://support.huaweicloud.com/usermanual-natgateway/nat_ces_0002.html)](tag:hc)[[NAT网关监控指标说明](https://support.huaweicloud.com/intl/zh-cn/usermanual-natgateway/nat_ces_0002.html)](tag:hk)[《NAT网关用户指南》中“NAT网关监控指标说明”章节](tag:ax) 云专线支持的维度请参见：[[支持的基础监控指标](https://support.huaweicloud.com/usermanual-dc/dc_04_0802.html)](tag:hc)[[支持的基础监控指标](https://support.huaweicloud.com/intl/zh-cn/usermanual-dc/dc_04_0802.html)](tag:hk)[《云专线用户指南》中“支持的基础监控指标”章节](tag:ax) **约束限制**： 不涉及 **取值范围**： NAT网关和云专线支持的维度。 **默认取值**： 不涉及
	FilterDims string `json:"filter_dims"`

	// **参数解释**： 查询TopN数据的时间点，UNIX时间戳，单位毫秒，示例：1785837834807。  **约束限制**： 不涉及 **取值范围**： 毫秒级时间戳，范围为0到9999999999999的字符串。 **默认取值**： 不涉及
	Timestamp string `json:"timestamp"`

	// **参数解释**： top排序值。 **约束限制**： 不涉及 **取值范围**： 1到200 **默认取值**： 200
	TopN *int32 `json:"top_n,omitempty"`
}

func (o ListSimpleTopNDimsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListSimpleTopNDimsRequest struct{}"
	}

	return strings.Join([]string{"ListSimpleTopNDimsRequest", string(data)}, " ")
}

type ListSimpleTopNDimsRequestNamespace struct {
	value string
}

type ListSimpleTopNDimsRequestNamespaceEnum struct {
	SYS_NAT   ListSimpleTopNDimsRequestNamespace
	SYS_DCAAS ListSimpleTopNDimsRequestNamespace
}

func GetListSimpleTopNDimsRequestNamespaceEnum() ListSimpleTopNDimsRequestNamespaceEnum {
	return ListSimpleTopNDimsRequestNamespaceEnum{
		SYS_NAT: ListSimpleTopNDimsRequestNamespace{
			value: "SYS.NAT",
		},
		SYS_DCAAS: ListSimpleTopNDimsRequestNamespace{
			value: "SYS.DCAAS",
		},
	}
}

func (c ListSimpleTopNDimsRequestNamespace) Value() string {
	return c.value
}

func (c ListSimpleTopNDimsRequestNamespace) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ListSimpleTopNDimsRequestNamespace) UnmarshalJSON(b []byte) error {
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
