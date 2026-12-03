package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// HypernodeType 超节点规格用户视图，包含用户可见的规格信息，不含管理属性
type HypernodeType struct {

	// **参数解释**: 超节点规格标识，用于唯一标识一个超节点规格。创建超节点时需指定此标识来选择对应的规格。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	Id *string `json:"id,omitempty"`

	// **参数解释**: 规格族名称，用于标识超节点所属的规格族。同一规格族下的超节点具有相似的硬件配置特征。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	Family *string `json:"family,omitempty"`

	Arch *ArchEnum `json:"arch,omitempty"`

	Generation *GenerationEnum `json:"generation,omitempty"`

	// **参数解释**: 超节点规格形态，用于区分PC16和A5-1D-POD。 **取值范围**:  - superpod: A5-1D-POD形态 - basepod: PC16形态
	HypernodeForm *HypernodeTypeHypernodeForm `json:"hypernode_form,omitempty"`

	ProductInfo *ProductInfo `json:"product_info,omitempty"`

	NodeInfo *NodeInfo `json:"node_info,omitempty"`

	NpuInfo *NpuInfo `json:"npu_info,omitempty"`

	NetworkInfo *NetworkInfo `json:"network_info,omitempty"`

	VolumeInfo *VolumeInfo `json:"volume_info,omitempty"`

	Status *HypernodeTypeStatusEnum `json:"status,omitempty"`
}

func (o HypernodeType) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "HypernodeType struct{}"
	}

	return strings.Join([]string{"HypernodeType", string(data)}, " ")
}

type HypernodeTypeHypernodeForm struct {
	value string
}

type HypernodeTypeHypernodeFormEnum struct {
	SUPERPOD HypernodeTypeHypernodeForm
	BASEPOD  HypernodeTypeHypernodeForm
}

func GetHypernodeTypeHypernodeFormEnum() HypernodeTypeHypernodeFormEnum {
	return HypernodeTypeHypernodeFormEnum{
		SUPERPOD: HypernodeTypeHypernodeForm{
			value: "superpod",
		},
		BASEPOD: HypernodeTypeHypernodeForm{
			value: "basepod",
		},
	}
}

func (c HypernodeTypeHypernodeForm) Value() string {
	return c.value
}

func (c HypernodeTypeHypernodeForm) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *HypernodeTypeHypernodeForm) UnmarshalJSON(b []byte) error {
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
