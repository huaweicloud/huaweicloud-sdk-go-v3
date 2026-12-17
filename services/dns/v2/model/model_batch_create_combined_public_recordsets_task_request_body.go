package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// BatchCreateCombinedPublicRecordsetsTaskRequestBody **参数解释：** 批量创建组合公网记录集任务请求，包含域名列表、记录集名称前缀及解析记录值等。 **约束限制：** 不涉及。
type BatchCreateCombinedPublicRecordsetsTaskRequestBody struct {

	// **参数解释：** 托管该记录的域名。 该字段为字符串数组，每个元素为一个公网域名名称。 **约束限制：** 不涉及。
	ZoneNames []string `json:"zone_names"`

	// **参数解释：** 主机记录。 该字段为字符串数组，每个元素为记录集名称的前缀，用于批量匹配以该前缀开头的记录集。 **约束限制：** 不涉及。
	RecordsetNamePrefixes []string `json:"recordset_name_prefixes"`

	// **参数解释：** 解析记录的值。不同类型解析记录对应的值的规则不同。 该字段为字符串数组，每个元素为一条解析记录值。 **约束限制：** 不涉及。
	Records []string `json:"records"`

	// **参数解释：** 记录集的类型。 **约束限制：** 不涉及。 **取值范围：** - A：将域名解析到指定的IPv4地址。 - AAAA：将域名解析到指定的IPv6地址。 - MX：指定域名对应的邮件服务器。 - CNAME：将域名解析到另一域名，或者多个域名映射到同一域名上。 - TXT：用于对域名进行标识和说明。 - SRV：用于记录某台服务器对外提供了哪些服务。 - NS：指定域名的权威DNS服务器。 - CAA：指定为域名颁发HTTPS证书的授权CA机构，仅支持公网域名解析。  **默认取值：** 不涉及。
	Type string `json:"type"`

	// **参数解释：** 解析线路ID[，获取线路ID请参见](tag:hws,hws_hk,hws_eu)[[获取线路ID](https://support.huaweicloud.com/api-dns/zh-cn_topic_0085546214.html)](tag:hws)[[获取线路ID](https://support.huaweicloud.com/intl/zh-cn/api-dns/zh-cn_topic_0085546214.html)](tag:hws_hk)[[获取线路ID](https://support.huaweicloud.com/eu/api-dns/en-us_topic_0085546214.html)](tag:hws_eu)[，也可通过查询自定义线路（ListCustomLine）或查询线路分组列表（ListLineGroups）接口获取](tag:hws,hws_hk,hws_eu)。  **约束限制：** 不涉及。 **取值范围：** 不涉及。 **默认取值：** default_view。
	Line *string `json:"line,omitempty"`

	// **参数解释：** 解析记录在本地DNS服务器的缓存时间，缓存时间越长更新生效越慢，以秒为单位。 **约束限制：** 不涉及。 **取值范围：** 1~2147483647。 **默认取值：** 300
	Ttl *int32 `json:"ttl,omitempty"`
}

func (o BatchCreateCombinedPublicRecordsetsTaskRequestBody) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchCreateCombinedPublicRecordsetsTaskRequestBody struct{}"
	}

	return strings.Join([]string{"BatchCreateCombinedPublicRecordsetsTaskRequestBody", string(data)}, " ")
}
