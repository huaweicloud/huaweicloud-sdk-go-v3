package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateRSetBatchLinesReq **参数解释：** 批量线路创建记录集请求，包含记录集基本信息及多条解析线路信息。 **约束限制：** 不涉及。
type CreateRSetBatchLinesReq struct {

	// **参数解释：** 域名，后缀需以zone name结束且为FQDN（Fully Qualified Domain Name，全称域名），即以“.”结束的完整主机名。 如“www.example.com.”。 **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** 不涉及。
	Name string `json:"name"`

	// **参数解释：** 记录集的描述信息。 **约束限制：** 不涉及。 **取值范围：** 长度不超过255个字符。 **默认取值：** 不涉及。
	Description *string `json:"description,omitempty"`

	// **参数解释：** 记录集的类型。 **约束限制：** 不涉及。 **取值范围：** - A：将域名解析到指定的IPv4地址。 - AAAA：将域名解析到指定的IPv6地址。 - MX：指定域名对应的邮件服务器。 - CNAME：将域名解析到另一域名，或者多个域名映射到同一域名上。 - TXT：用于对域名进行标识和说明。 - SRV：用于记录某台服务器对外提供了哪些服务。 - NS：指定域名的权威DNS服务器。 - SOA：提供域名的基本信息和权威服务器的详细信息。 - CAA：指定为域名颁发HTTPS证书的授权CA机构，仅支持公网域名解析。  **默认取值：** 不涉及。
	Type string `json:"type"`

	// **参数解释：** 解析线路域名参数。 该字段为数组，每个元素包含解析线路、TTL、权重及解析记录值。 **约束限制：** 最多支持50个。
	Lines []BatchCreateRecordSetWithLine `json:"lines"`
}

func (o CreateRSetBatchLinesReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateRSetBatchLinesReq struct{}"
	}

	return strings.Join([]string{"CreateRSetBatchLinesReq", string(data)}, " ")
}
