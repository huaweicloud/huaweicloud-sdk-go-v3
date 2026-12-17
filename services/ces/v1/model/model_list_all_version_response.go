package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListAllVersionResponse Response Object
type ListAllVersionResponse struct {

	// **参数解释**： 描述version相关对象的列表。
	Versions       *[]ApiVersionResp `json:"versions,omitempty"`
	HttpStatusCode int               `json:"-"`
}

func (o ListAllVersionResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListAllVersionResponse struct{}"
	}

	return strings.Join([]string{"ListAllVersionResponse", string(data)}, " ")
}
