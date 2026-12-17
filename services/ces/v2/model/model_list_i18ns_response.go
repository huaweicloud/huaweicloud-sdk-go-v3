package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListI18nsResponse Response Object
type ListI18nsResponse struct {

	// **参数解释**: 国际化词条列表。 **取值范围**: 不涉及
	I18ns map[string]interface{} `json:"i18ns,omitempty"`

	// **参数解释**: 国际化词条总数。 **取值范围**: 不涉及
	Count          *int32 `json:"count,omitempty"`
	HttpStatusCode int    `json:"-"`
}

func (o ListI18nsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListI18nsResponse struct{}"
	}

	return strings.Join([]string{"ListI18nsResponse", string(data)}, " ")
}
