package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

type GetResourceGroupResources struct {

	// **参数解释**： 按事件告警状态信息进行过滤。 **取值范围**： - health: 表示无告警。 - unhealthy: 表示告警中。 - no_alarm_rule: 表示未设置告警规则。
	Status GetResourceGroupResourcesStatus `json:"status"`

	// **参数解释**： 按事件告警状态信息进行过滤。 **取值范围**： - health: 表示无告警。 - unhealthy: 表示告警中。 - no_alarm_rule: 表示未设置告警规则。
	EventStatus *GetResourceGroupResourcesEventStatus `json:"event_status,omitempty"`

	// 资源的维度信息
	Dimensions []ResourceDimension `json:"dimensions"`

	// **参数解释**： 企业项目ID。如何查询企业项目ID，请参考[[获取企业项目ID](https://support.huaweicloud.com/api-ces/ces_03_0061.html)](tag:hc)[[获取企业项目ID](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0061.html)](tag:hk)[[获取企业项目ID](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0061.html)](tag:hws_eu)[[获取企业项目ID](ces_03_0061.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)。     **取值范围**： 只能包含小写字母、数字、“-”。0 代表默认企业项目ID。
	ExtendRelationId *string `json:"extend_relation_id,omitempty"`

	// **参数解释**： 资源的tag信息,格式为key/value的json字符串,样例为\"{\\\"sss\\\":\\\"aaa\\\"}\"。 **取值范围**： 字符串长度0到10240。
	Tags *string `json:"tags,omitempty"`

	// **参数解释**： 资源名称。 **取值范围**： 长度0到128个字符。
	ResourceName *string `json:"resource_name,omitempty"`

	// **参数解释**： 当资源层级为云产品时的云产品名称，一般由\"服务命名空间，服务首层维度名称\"组成，如\"SYS.ECS,instance_id\"。 **取值范围**： 长度为0到128个字符。
	ProductName *string `json:"product_name,omitempty"`

	ResourceLevel *ResourceLevelResp `json:"resource_level,omitempty"`

	// **参数解释**： 此字段**已废弃**。企业项目ID，值固定为空。 **取值范围**： 由数字、字母和-组成，字符串长度范围1到128。
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`
}

func (o GetResourceGroupResources) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "GetResourceGroupResources struct{}"
	}

	return strings.Join([]string{"GetResourceGroupResources", string(data)}, " ")
}

type GetResourceGroupResourcesStatus struct {
	value string
}

type GetResourceGroupResourcesStatusEnum struct {
	HEALTH        GetResourceGroupResourcesStatus
	UNHEALTHY     GetResourceGroupResourcesStatus
	NO_ALARM_RULE GetResourceGroupResourcesStatus
}

func GetGetResourceGroupResourcesStatusEnum() GetResourceGroupResourcesStatusEnum {
	return GetResourceGroupResourcesStatusEnum{
		HEALTH: GetResourceGroupResourcesStatus{
			value: "health",
		},
		UNHEALTHY: GetResourceGroupResourcesStatus{
			value: "unhealthy",
		},
		NO_ALARM_RULE: GetResourceGroupResourcesStatus{
			value: "no_alarm_rule",
		},
	}
}

func (c GetResourceGroupResourcesStatus) Value() string {
	return c.value
}

func (c GetResourceGroupResourcesStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *GetResourceGroupResourcesStatus) UnmarshalJSON(b []byte) error {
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

type GetResourceGroupResourcesEventStatus struct {
	value string
}

type GetResourceGroupResourcesEventStatusEnum struct {
	HEALTH        GetResourceGroupResourcesEventStatus
	UNHEALTHY     GetResourceGroupResourcesEventStatus
	NO_ALARM_RULE GetResourceGroupResourcesEventStatus
}

func GetGetResourceGroupResourcesEventStatusEnum() GetResourceGroupResourcesEventStatusEnum {
	return GetResourceGroupResourcesEventStatusEnum{
		HEALTH: GetResourceGroupResourcesEventStatus{
			value: "health",
		},
		UNHEALTHY: GetResourceGroupResourcesEventStatus{
			value: "unhealthy",
		},
		NO_ALARM_RULE: GetResourceGroupResourcesEventStatus{
			value: "no_alarm_rule",
		},
	}
}

func (c GetResourceGroupResourcesEventStatus) Value() string {
	return c.value
}

func (c GetResourceGroupResourcesEventStatus) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *GetResourceGroupResourcesEventStatus) UnmarshalJSON(b []byte) error {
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
