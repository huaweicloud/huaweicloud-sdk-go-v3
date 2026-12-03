package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteHyperGroupRequest Request Object
type DeleteHyperGroupRequest struct {

	// **参数解释**: 超节点组唯一标识UUID。 **取值范围**: UUID格式，[a-fA-F0-9]{8}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{4}-[a-fA-F0-9]{12}。
	HyperGroupId string `json:"hyper_group_id"`
}

func (o DeleteHyperGroupRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteHyperGroupRequest struct{}"
	}

	return strings.Join([]string{"DeleteHyperGroupRequest", string(data)}, " ")
}
