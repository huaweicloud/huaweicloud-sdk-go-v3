package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ListNameServersResponse Response Object
type ListNameServersResponse struct {

	// **参数解释：** 名称服务器列表对象。 该字段为数组，每个元素包含DNS名称服务器的优先级和地址等信息，用于解析该域名的DNS请求。
	Nameservers    *[]NameServersResp `json:"nameservers,omitempty"`
	HttpStatusCode int                `json:"-"`
}

func (o ListNameServersResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ListNameServersResponse struct{}"
	}

	return strings.Join([]string{"ListNameServersResponse", string(data)}, " ")
}
