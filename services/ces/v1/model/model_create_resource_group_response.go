package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateResourceGroupResponse Response Object
type CreateResourceGroupResponse struct {

	// **参数解释**： 资源分组ID，如：rg1606377637506DmVOENVyL。 **取值范围**： 以\"rg\"开头，后面跟着22个字母或数字。
	GroupId        *string `json:"group_id,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o CreateResourceGroupResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateResourceGroupResponse struct{}"
	}

	return strings.Join([]string{"CreateResourceGroupResponse", string(data)}, " ")
}
