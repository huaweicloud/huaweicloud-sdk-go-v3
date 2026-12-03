package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateHyperGroupResponse Response Object
type CreateHyperGroupResponse struct {

	// **参数解释**: 超节点组唯一标识UUID，由系统生成。 **取值范围**: UUID格式。
	Id             *string `json:"id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o CreateHyperGroupResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateHyperGroupResponse struct{}"
	}

	return strings.Join([]string{"CreateHyperGroupResponse", string(data)}, " ")
}
