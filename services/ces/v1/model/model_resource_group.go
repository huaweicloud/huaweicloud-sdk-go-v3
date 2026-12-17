package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ResourceGroup 资源分组中的资源信息
type ResourceGroup struct {

	// **参数解释**： 资源类型。即命名空间，如弹性云服务器的资源命名空间为：SYS.ECS；各服务命名空间请参阅[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。 **取值范围**： 格式为service.item，如SYS.ECS（弹性云服务器）；service和item必须是字符串，必须以字母开头，只能包含0-9/a-z/A-Z/_。
	Namespace *string `json:"namespace,omitempty"`

	// **参数解释**： 资源的维度信息
	Dimensions *[]MetricsDimensionResp `json:"dimensions,omitempty"`

	// **参数解释**： 资源健康状态。 **取值范围**： - health: 表示无告警 - unhealth: 表示告警中 - no_alarm_rule: 表示未设置告警规则
	Status *ResourceGroupStatus `json:"status,omitempty"`

	// **参数解释**： 事件类型。该参数已废弃，不再使用，请忽略该字段。
	EventType *int32 `json:"event_type,omitempty"`

	// **参数解释**： 资源名称。已废弃。
	Name *string `json:"name,omitempty"`

	// **参数解释**： 云产品名称。已废弃。
	ProductName *string `json:"product_name,omitempty"`

	// **参数解释**： 资源层级。已废弃。
	ResourceLevel *string `json:"resource_level,omitempty"`
}

func (o ResourceGroup) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ResourceGroup struct{}"
	}

	return strings.Join([]string{"ResourceGroup", string(data)}, " ")
}

type ResourceGroupStatus struct {
	value string
}

type ResourceGroupStatusEnum struct {
	HEALTH        ResourceGroupStatus
	UNHEALTH      ResourceGroupStatus
	NO_ALARM_RULE ResourceGroupStatus
}

func GetResourceGroupStatusEnum() ResourceGroupStatusEnum {
	return ResourceGroupStatusEnum{
		HEALTH: ResourceGroupStatus{
			value: "health",
		},
		UNHEALTH: ResourceGroupStatus{
			value: "unhealth",
		},
		NO_ALARM_RULE: ResourceGroupStatus{
			value: "no_alarm_rule",
		},
	}
}

func (c ResourceGroupStatus) Value() string {
	return c.value
}

func (c ResourceGroupStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ResourceGroupStatus) UnmarshalJSON(b []byte) error {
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
