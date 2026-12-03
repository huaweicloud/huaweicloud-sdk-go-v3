package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// ShowHypernodeTypeResponse Response Object
type ShowHypernodeTypeResponse struct {

	// **参数解释**: 超节点规格标识，用于唯一标识一个超节点规格。创建超节点时需指定此标识来选择对应的规格。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	Id *string `json:"id,omitempty"`

	// **参数解释**: 规格族名称，用于标识超节点所属的规格族。同一规格族下的超节点具有相似的硬件配置特征。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	Family *string `json:"family,omitempty"`

	Arch *ArchEnum `json:"arch,omitempty"`

	Generation *GenerationEnum `json:"generation,omitempty"`

	// **参数解释**: 超节点规格形态，用于区分PC16和A5-1D-POD。 **取值范围**:  - superpod: A5-1D-POD形态 - basepod: PC16形态
	HypernodeForm *ShowHypernodeTypeResponseHypernodeForm `json:"hypernode_form,omitempty"`

	ProductInfo *ProductInfo `json:"product_info,omitempty"`

	NodeInfo *NodeInfo `json:"node_info,omitempty"`

	NpuInfo *NpuInfo `json:"npu_info,omitempty"`

	NetworkInfo *NetworkInfo `json:"network_info,omitempty"`

	VolumeInfo *VolumeInfo `json:"volume_info,omitempty"`

	Status         *HypernodeTypeStatusEnum `json:"status,omitempty"`
	HttpStatusCode int                      `json:"-"`
}

func (o ShowHypernodeTypeResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowHypernodeTypeResponse struct{}"
	}

	return strings.Join([]string{"ShowHypernodeTypeResponse", string(data)}, " ")
}

type ShowHypernodeTypeResponseHypernodeForm struct {
	value string
}

type ShowHypernodeTypeResponseHypernodeFormEnum struct {
	SUPERPOD ShowHypernodeTypeResponseHypernodeForm
	BASEPOD  ShowHypernodeTypeResponseHypernodeForm
}

func GetShowHypernodeTypeResponseHypernodeFormEnum() ShowHypernodeTypeResponseHypernodeFormEnum {
	return ShowHypernodeTypeResponseHypernodeFormEnum{
		SUPERPOD: ShowHypernodeTypeResponseHypernodeForm{
			value: "superpod",
		},
		BASEPOD: ShowHypernodeTypeResponseHypernodeForm{
			value: "basepod",
		},
	}
}

func (c ShowHypernodeTypeResponseHypernodeForm) Value() string {
	return c.value
}

func (c ShowHypernodeTypeResponseHypernodeForm) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *ShowHypernodeTypeResponseHypernodeForm) UnmarshalJSON(b []byte) error {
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
