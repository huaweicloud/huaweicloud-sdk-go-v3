package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListClientVersionUsersResponse Response Object
type ListClientVersionUsersResponse struct {

	// 总记录数。
	TotalCount *int64 `json:"total_count,omitempty"`

	// 用户列表。
	Users          *[]ClientVersionUser `json:"users,omitempty"`
	HttpStatusCode int                  `json:"-"`
}

func (o ListClientVersionUsersResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListClientVersionUsersResponse struct{}"
	}

	return strings.Join([]string{"ListClientVersionUsersResponse", string(data)}, " ")
}
