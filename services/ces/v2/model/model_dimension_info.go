package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// DimensionInfo **参数解释**： 维度信息列表。       **约束限制**： 不涉及。
type DimensionInfo struct {

	// **参数解释**： 维度名称。各服务资源的维度名称，请参阅具体云服务的文档。您可以直接从[[支持监控的服务列表](https://support.huaweicloud.com/api-ces/ces_03_0059.html)](tag:hc)[[支持监控的服务列表](https://support.huaweicloud.com/intl/zh-cn/api-ces/ces_03_0059.html)](tag:hk)[[支持监控的服务列表](https://support.huaweicloud.com/eu/en-us/api-ces/ces_03_0059.html)](tag:hws_eu)[[支持监控的服务列表](ces_03_0059.xml)](tag:ax,cmcc,ctc,dt,dt_test,hcso_dt,fcs,fcs_vm,mix,g42,hk_g42,hk_sbc,hk_tm,hk_vdf,hws_ocb,ocb,sbc,srg)页面导航至相应文档。 **约束限制**： 不涉及。 **取值范围**： 必须以字母开头，只能包含0-9/a-z/A-Z/_/-，多维度用\",\"分隔，每个维度的最大长度为32。总长度为1到131个字符。目前最大支持4个维度。举例：单维度场景：instance_id；多维度场景：instance_id,disk。 **默认取值**： 不涉及。
	Name string `json:"name"`

	// **参数解释**： 资源类型。 **约束限制**： - view参数取值为柱状图 条形图 环形柱状图 表格时，filter_type参数不支持指定资源类型。 - rollup_enable参数为空时，filter_type参数不支持资源分组类型。 **取值范围**： - all_instances: 全部资源 - specific_instances: 指定资源 - resource_groups：资源分组 **默认取值**： 不涉及。
	FilterType DimensionInfoFilterType `json:"filter_type"`

	// **参数解释**： 维度值列表。 **约束限制**： 当filter_type为all_instances时，该值为空。 当filter_type为specific_instances时，最多选择200个资源。 当filter_type为resource_groups时，只能选择一个资源分组，值为资源分组id。
	Values *[]string `json:"values,omitempty"`
}

func (o DimensionInfo) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DimensionInfo struct{}"
	}

	return strings.Join([]string{"DimensionInfo", string(data)}, " ")
}

type DimensionInfoFilterType struct {
	value string
}

type DimensionInfoFilterTypeEnum struct {
	ALL_INSTANCES      DimensionInfoFilterType
	SPECIFIC_INSTANCES DimensionInfoFilterType
	RESOURCE_GROUPS    DimensionInfoFilterType
}

func GetDimensionInfoFilterTypeEnum() DimensionInfoFilterTypeEnum {
	return DimensionInfoFilterTypeEnum{
		ALL_INSTANCES: DimensionInfoFilterType{
			value: "all_instances",
		},
		SPECIFIC_INSTANCES: DimensionInfoFilterType{
			value: "specific_instances",
		},
		RESOURCE_GROUPS: DimensionInfoFilterType{
			value: "resource_groups",
		},
	}
}

func (c DimensionInfoFilterType) Value() string {
	return c.value
}

func (c DimensionInfoFilterType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *DimensionInfoFilterType) UnmarshalJSON(b []byte) error {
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
