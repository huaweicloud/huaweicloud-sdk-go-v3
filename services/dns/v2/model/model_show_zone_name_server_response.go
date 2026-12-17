package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// ShowZoneNameServerResponse Response Object
type ShowZoneNameServerResponse struct {

	// **参数解释：** 是否全部为华为云DNS服务器地址。 **取值范围：** - true：全部为华为云DNS服务器地址。 - false：不全部为华为云DNS服务器地址。
	AllHwDns *bool `json:"all_hw_dns,omitempty"`

	// **参数解释：** 是否包含华为云DNS服务器地址。 **取值范围：** - true：包含华为云DNS服务器地址。 - false：不包含华为云DNS服务器地址。
	IncludeHwDns *bool `json:"include_hw_dns,omitempty"`

	// **参数解释：** DNS服务器地址。 该字段为字符串数组，每个元素为一个DNS服务器地址。
	DnsServers *[]string `json:"dns_servers,omitempty"`

	// **参数解释：** 期望的DNS服务器地址。 该字段为字符串数组，每个元素为一个期望的DNS服务器地址。
	ExpectedDnsServers *[]string `json:"expected_dns_servers,omitempty"`

	// **参数解释：** 公网域名。 **取值范围：** 不涉及。
	DomainName     *string `json:"domain_name,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o ShowZoneNameServerResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ShowZoneNameServerResponse struct{}"
	}

	return strings.Join([]string{"ShowZoneNameServerResponse", string(data)}, " ")
}
