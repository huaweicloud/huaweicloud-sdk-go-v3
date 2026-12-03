package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowHyperGroupRequest Request Object
type ShowHyperGroupRequest struct {

	// **参数解释**: 超节点组唯一标识UUID。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	HyperGroupId string `json:"hyper_group_id"`
}

func (o ShowHyperGroupRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowHyperGroupRequest struct{}"
	}

	return strings.Join([]string{"ShowHyperGroupRequest", string(data)}, " ")
}
