package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowResourceFlavorResponse Response Object
type ShowResourceFlavorResponse struct {

	// **参数解释**：资源的API版本。 **取值范围**：可选值如下： - v1：当前资源版本为v1
	ApiVersion *string `json:"apiVersion,omitempty"`

	// **参数解释**：资源的类型。 **取值范围**：可选值如下： - ResourceFlavor：资源规格
	Kind *string `json:"kind,omitempty"`

	Metadata *ResourceFlavorMetadata `json:"metadata,omitempty"`

	Spec *ResourceFlavorSpec `json:"spec,omitempty"`

	Status         *ResourceFlavorStatus `json:"status,omitempty"`
	HttpStatusCode int                   `json:"-"`
}

func (o ShowResourceFlavorResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowResourceFlavorResponse struct{}"
	}

	return strings.Join([]string{"ShowResourceFlavorResponse", string(data)}, " ")
}
