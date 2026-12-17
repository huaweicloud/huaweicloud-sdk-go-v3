package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

// EnableDnssecConfigResponse Response Object
type EnableDnssecConfigResponse struct {

	// **参数解释：** 域名。DNSSEC配置所属的公网域名。 **取值范围：** 不涉及。
	ZoneName *string `json:"zone_name,omitempty"`

	// **参数解释：** 密钥标签。用于标识DNSSEC签名所使用的密钥。 **取值范围：** 不涉及。
	KeyTag *int32 `json:"key_tag,omitempty"`

	// **参数解释：** 旗标。DNSKEY记录的标志位，用于标识密钥的用途和属性。 **取值范围：** 不涉及。
	Flag *int32 `json:"flag,omitempty"`

	// **参数解释：** 摘要算法。用于计算DS记录中公钥的摘要。 **取值范围：** 不涉及。
	DigestAlgorithm *string `json:"digest_algorithm,omitempty"`

	// **参数解释：** 摘要算法类型。用于标识DS记录中计算摘要所用的算法。 **取值范围：** 不涉及。
	DigestType *int32 `json:"digest_type,omitempty"`

	// **参数解释：** 摘要。根据摘要算法对公钥计算得到的摘要数据。 **取值范围：** 不涉及。
	Digest *string `json:"digest,omitempty"`

	// **参数解释：** 签名算法。用于标识生成DNSSEC签名所用的算法（如ECDSAP256SHA256）。 **取值范围：** 不涉及。
	Signature *string `json:"signature,omitempty"`

	// **参数解释：** 签名算法类型。用于标识生成签名所用的算法的编号（如13对应ECDSAP256SHA256）。 **取值范围：** 不涉及。
	SignatureType *int32 `json:"signature_type,omitempty"`

	// **参数解释：** 公有密钥。密钥签名密钥(KSK)的公钥，用于签名其他密钥并参与信任链构建。 **取值范围：** 不涉及。
	KskPublicKey *string `json:"ksk_public_key,omitempty"`

	// **参数解释：** DS记录。DS(Delegation Signer)记录，用于在父域与子域之间传递信任链。 **取值范围：** 不涉及。
	DsRecord *string `json:"ds_record,omitempty"`

	// **参数解释：** 创建时间。 使用UTC+0时间格式，格式为yyyy-MM-dd'T'HH:mm:ss.SSS，例如：2023-01-01T12:00:00.000。 **取值范围：** 不涉及。
	CreatedAt *string `json:"created_at,omitempty"`

	// **参数解释：** 更新时间。 使用UTC+0时间格式，格式为yyyy-MM-dd'T'HH:mm:ss.SSS，例如：2023-01-01T12:00:00.000。 **取值范围：** 不涉及。
	UpdatedAt *string `json:"updated_at,omitempty"`

	// **参数解释：** DNSSEC配置状态。 **取值范围：** - ENABLE：启用 - DISABLE：关闭
	Status         *string `json:"status,omitempty"`
	HttpStatusCode int     `json:"-"`
}

func (o EnableDnssecConfigResponse) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "EnableDnssecConfigResponse struct{}"
	}

	return strings.Join([]string{"EnableDnssecConfigResponse", string(data)}, " ")
}
