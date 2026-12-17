package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ResourceFlavorSpec 资源规格描述信息。
type ResourceFlavorSpec struct {

	// **参数解释**：资源规格类型。 **取值范围**：可选值如下： - Dedicate：物理资源规格。物理资源规格可以创建节点资源。 [- Logical：逻辑资源规格。](tag:hcso)
	Type *string `json:"type,omitempty"`

	// **参数解释**：资源规格实例的计算架构。 **取值范围**：可选值如下： - x86：x86架构。 - arm64：ARM架构。
	CpuArch *string `json:"cpuArch,omitempty"`

	// **参数解释**：资源规格实例的CPU核心数量。 **取值范围**：不涉及。
	Cpu *string `json:"cpu,omitempty"`

	// **参数解释**：资源规格实例的内存大小。以Gi为单位。 **取值范围**：不涉及。
	Memory *string `json:"memory,omitempty"`

	Gpu *ResourceFlavorXpu `json:"gpu,omitempty"`

	Npu *ResourceFlavorXpu `json:"npu,omitempty"`

	// **参数解释**：资源规格实例的存储资源信息。
	DataVolume *[]ResourceFlavorSpecDataVolume `json:"dataVolume,omitempty"`

	// **参数解释**：资源规格支持的计费模式。
	BillingModes *[]int32 `json:"billingModes,omitempty"`

	// **参数解释**：资源规格计费码。 **取值范围**：不涉及。
	BillingCode *string `json:"billingCode,omitempty"`

	// **参数解释**：资源规格支持的作业类型列表。
	JobFlavors *[]string `json:"jobFlavors,omitempty"`

	// **参数解释**：规格内置的数据盘列表。
	DataVolumes *[]DataVolumeItem `json:"dataVolumes,omitempty"`

	RootVolume *RootVolume `json:"rootVolume,omitempty"`

	// **参数解释**：资源规格使用的节点配置模板。 **取值范围**：不涉及。
	NodeConfigTemplate *string `json:"nodeConfigTemplate,omitempty"`

	// **参数解释**：资源规格支持按步长创建节点的信息。
	CreatingSteps *[]FlavorCreatingStepVo `json:"creatingSteps,omitempty"`

	// **参数解释**：裸金属服务器启动源。 **取值范围**：枚举值如下： - LocalDisk：本地盘 - Volume：云硬盘（快速发放）
	FlavorBootType *ResourceFlavorSpecFlavorBootType `json:"flavorBootType,omitempty"`

	// **参数解释**：磁盘物理规格描述信息。 **取值范围**：不涉及。
	LocalDiskDetail *string `json:"localDiskDetail,omitempty"`

	AttachableQuantity *AttachableQuantityVo `json:"attachableQuantity,omitempty"`
}

func (o ResourceFlavorSpec) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ResourceFlavorSpec struct{}"
	}

	return strings.Join([]string{"ResourceFlavorSpec", string(data)}, " ")
}

type ResourceFlavorSpecFlavorBootType struct {
	value string
}

type ResourceFlavorSpecFlavorBootTypeEnum struct {
	LOCAL_DISK ResourceFlavorSpecFlavorBootType
	VOLUME     ResourceFlavorSpecFlavorBootType
}

func GetResourceFlavorSpecFlavorBootTypeEnum() ResourceFlavorSpecFlavorBootTypeEnum {
	return ResourceFlavorSpecFlavorBootTypeEnum{
		LOCAL_DISK: ResourceFlavorSpecFlavorBootType{
			value: "LocalDisk",
		},
		VOLUME: ResourceFlavorSpecFlavorBootType{
			value: "Volume",
		},
	}
}

func (c ResourceFlavorSpecFlavorBootType) Value() string {
	return c.value
}

func (c ResourceFlavorSpecFlavorBootType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ResourceFlavorSpecFlavorBootType) UnmarshalJSON(b []byte) error {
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
