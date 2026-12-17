package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// CreateLineGroupsReq **参数解释：** 创建线路分组请求，包含分组名称及所含解析线路等信息。 **约束限制：** 不涉及。
type CreateLineGroupsReq struct {

	// **参数解释：** 线路分组名称。 **约束限制：** 不能与自定义线路名称、预制线路名称重复。 **取值范围：** 1-64个字符，支持数字、字母、中文、_（下划线）、-（中划线）、.（点）。 **默认取值：** 不涉及。
	Name string `json:"name"`

	// **参数解释：** 线路分组的描述信息。 **约束限制：** 不涉及。 **取值范围：** 长度不超过255个字符。 **默认取值：** 默认为空。
	Description *string `json:"description,omitempty"`

	// **参数解释：** 线路分组包含的线路列表，每个元素为一条解析线路ID[，获取线路ID请参见](tag:hws,hws_hk,hws_eu)[[获取线路ID](https://support.huaweicloud.com/api-dns/zh-cn_topic_0085546214.html)](tag:hws)[[获取线路ID](https://support.huaweicloud.com/intl/zh-cn/api-dns/zh-cn_topic_0085546214.html)](tag:hws_hk)[[获取线路ID](https://support.huaweicloud.com/eu/api-dns/en-us_topic_0085546214.html)](tag:hws_eu)。  **约束限制：** 最少为2个线路，最多不超过500个线路。
	Lines []string `json:"lines"`
}

func (o CreateLineGroupsReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateLineGroupsReq struct{}"
	}

	return strings.Join([]string{"CreateLineGroupsReq", string(data)}, " ")
}
