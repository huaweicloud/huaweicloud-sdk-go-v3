package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// FlavorDetail 规格详情，字段与创建集群请求中的节点配置对应。
type FlavorDetail struct {

	// **参数解释**：节点规格，与创建集群请求中 cluster_instance_info.flavor 取值一致，可直接展示，例如 8U32G 表示 8 核 32 GB。 **约束限制**：不涉及。 **取值范围**：长度 1-64 个字符，只允许字母与数字。 **默认取值**：不涉及。
	Flavor string `json:"flavor"`

	// **参数解释**：vCPU 核数，用于按规格大小排序或筛选。 **约束限制**：不涉及。 **取值范围**：1-1024。 **默认取值**：不涉及。
	Cpu int32 `json:"cpu"`

	// **参数解释**：内存大小，单位 GB，与 cpu 共同构成 flavor。 **约束限制**：不涉及。 **取值范围**：1-8192。 **默认取值**：不涉及。
	MemoryGb int32 `json:"memory_gb"`

	// **参数解释**：存储类型，对应页面上的存储类型选项，与创建集群请求中 feature_map.flavor_disk_type 取值一致。 **约束限制**：不涉及。 **取值范围**：evs_type（云存储）。 **默认取值**：不涉及。
	FlavorDiskType FlavorDetailFlavorDiskType `json:"flavor_disk_type"`

	// **参数解释**：单节点磁盘容量的可选范围，单位 GB，与创建集群请求中 cluster_instance_info.volume_size 对应。 **约束限制**：不涉及。规格在该区间内自由取值。 **取值范围**：形如 40-32000 的区间字符串。 **默认取值**：不涉及。
	VolumeSizeRange string `json:"volume_size_range"`

	// **参数解释**：该规格在本区域各可用区的售卖状态，每个元素是以可用区编码为键、售卖状态为值的对象。 **约束限制**：不涉及。数组覆盖本区域全部可用区，未返回该规格的可用区状态为 sellout。 **取值范围**：数组元素个数 1-64；值取 normal（可售）、sellout（当前不可售）。 **默认取值**：不涉及。
	AzStatus []map[string]string `json:"az_status"`
}

func (o FlavorDetail) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "FlavorDetail struct{}"
	}

	return strings.Join([]string{"FlavorDetail", string(data)}, " ")
}

type FlavorDetailFlavorDiskType struct {
	value string
}

type FlavorDetailFlavorDiskTypeEnum struct {
	EVS_TYPE FlavorDetailFlavorDiskType
}

func GetFlavorDetailFlavorDiskTypeEnum() FlavorDetailFlavorDiskTypeEnum {
	return FlavorDetailFlavorDiskTypeEnum{
		EVS_TYPE: FlavorDetailFlavorDiskType{
			value: "evs_type",
		},
	}
}

func (c FlavorDetailFlavorDiskType) Value() string {
	return c.value
}

func (c FlavorDetailFlavorDiskType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *FlavorDetailFlavorDiskType) UnmarshalJSON(b []byte) error {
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
