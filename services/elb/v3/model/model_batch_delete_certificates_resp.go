package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type BatchDeleteCertificatesResp struct {

	// 证书ID。
	Id string `json:"id"`

	// **参数解释**： 对应id的证书删除后的结果。 **取值范围**： - not found：证书不存在。 - successful：删除成功。
	RetStatus string `json:"ret_status"`

	// **参数解释**： 错误码，删除失败时返回此字段。 **取值范围**： 不涉及。
	RetCode *string `json:"ret_code,omitempty"`
}

func (o BatchDeleteCertificatesResp) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "BatchDeleteCertificatesResp struct{}"
	}

	return strings.Join([]string{"BatchDeleteCertificatesResp", string(data)}, " ")
}
