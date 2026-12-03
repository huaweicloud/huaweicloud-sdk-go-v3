package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type ResendEmailReq struct {

	// 邮件模板ID。
	TemplateId *string `json:"template_id,omitempty"`

	// 短信模板ID。
	PhoneTemplateId *string `json:"phone_template_id,omitempty"`

	// 站点ID列表，用于多站点场景指定接入地址。不传时默认取第一个站点。
	SiteIds *[]string `json:"site_ids,omitempty"`
}

func (o ResendEmailReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "ResendEmailReq struct{}"
	}

	return strings.Join([]string{"ResendEmailReq", string(data)}, " ")
}
