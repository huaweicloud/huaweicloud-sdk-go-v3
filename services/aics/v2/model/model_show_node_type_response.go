package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowNodeTypeResponse Response Object
type ShowNodeTypeResponse struct {

	// **参数解释**: 节点规格标识，用于唯一标识一个节点规格。创建节点时需指定此标识来选择对应的规格。 **取值范围**: 长度1-64，只能由英文字母、数字及\"_\"、\"-\"、\".\"组成。
	Id *string `json:"id,omitempty"`

	Arch *ArchEnum `json:"arch,omitempty"`

	Generation *GenerationEnum `json:"generation,omitempty"`

	ProductInfo *ProductInfo `json:"product_info,omitempty"`

	NodeInfo *NodeTypeNodeInfo `json:"node_info,omitempty"`

	NpuInfo *NodeTypeNpuInfo `json:"npu_info,omitempty"`

	NetworkInfo *NetworkInfo `json:"network_info,omitempty"`

	VolumeInfo *VolumeInfo `json:"volume_info,omitempty"`

	Status         *NodeTypeStatusEnum `json:"status,omitempty"`
	HttpStatusCode int                 `json:"-"`
}

func (o ShowNodeTypeResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowNodeTypeResponse struct{}"
	}

	return strings.Join([]string{"ShowNodeTypeResponse", string(data)}, " ")
}
