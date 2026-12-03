package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// DeleteUpgradeRecordDetailsRequest Request Object
type DeleteUpgradeRecordDetailsRequest struct {
	Body *DeleteUpgradeRecordDetailsReq `json:"body,omitempty"`
}

func (o DeleteUpgradeRecordDetailsRequest) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "DeleteUpgradeRecordDetailsRequest struct{}"
	}

	return strings.Join([]string{"DeleteUpgradeRecordDetailsRequest", string(data)}, " ")
}
