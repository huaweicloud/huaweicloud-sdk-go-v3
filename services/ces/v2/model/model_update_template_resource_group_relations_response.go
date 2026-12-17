package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// UpdateTemplateResourceGroupRelationsResponse Response Object
type UpdateTemplateResourceGroupRelationsResponse struct {
	HttpStatusCode int `json:"-"`
}

func (o UpdateTemplateResourceGroupRelationsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "UpdateTemplateResourceGroupRelationsResponse struct{}"
	}

	return strings.Join([]string{"UpdateTemplateResourceGroupRelationsResponse", string(data)}, " ")
}
