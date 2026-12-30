package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

type FlavorDetail struct {

	// **参数解释**：节点规格，可直接展示，例如8U32G表示8核32GB。 **取值范围**：只能由英文字母和数字组成，且长度为1-64个字符。
	Flavor string `json:"flavor"`

	// **参数解释**：vCPU核数，用于按规格大小排序或筛选。 **取值范围**：1-1024。
	Cpu int32 `json:"cpu"`

	// **参数解释**：内存大小，单位GB，与cpu共同构成flavor。 **取值范围**：1-8192。
	MemoryGb int32 `json:"memory_gb"`

	// **参数解释**：存储类型，对应页面上的存储类型选项。 **取值范围**：evs_type：云存储。
	FlavorDiskType FlavorDetailFlavorDiskType `json:"flavor_disk_type"`

	// **参数解释**：单节点磁盘容量的可选范围，单位GB。 **取值范围**：例如“40-32000”的区间字符串。
	VolumeSizeRange string `json:"volume_size_range"`

	// **参数解释**：该规格在本区域各可用区的售卖状态，每个元素是以可用区编码为键、售卖状态为值的对象。 **取值范围**：数组元素个数1-64。 - normal：可售 - sellout：当前不可售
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
