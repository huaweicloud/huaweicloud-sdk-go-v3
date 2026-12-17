package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateResourceGroupTemplateRelationsResponse Response Object
type UpdateResourceGroupTemplateRelationsResponse struct {
	HttpStatusCode int `json:"-"`
}

func (o UpdateResourceGroupTemplateRelationsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateResourceGroupTemplateRelationsResponse struct{}"
	}

	return strings.Join([]string{"UpdateResourceGroupTemplateRelationsResponse", string(data)}, " ")
}
