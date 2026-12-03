package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteUpgradeRecordDetailsResponse Response Object
type DeleteUpgradeRecordDetailsResponse struct {
	Body           *interface{} `json:"body,omitempty"`
	HttpStatusCode int          `json:"-"`
}

func (o DeleteUpgradeRecordDetailsResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteUpgradeRecordDetailsResponse struct{}"
	}

	return strings.Join([]string{"DeleteUpgradeRecordDetailsResponse", string(data)}, " ")
}
