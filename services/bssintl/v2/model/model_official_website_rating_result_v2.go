package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type OfficialWebsiteRatingResultV2 struct {

	// 官网价格。单位为美元
	OfficialWebsiteAmount *string `json:"official_website_amount,omitempty"`

	// 固定分期价格场景下，分期金额的官网价。
	InstallmentOfficialWebsiteAmount *string `json:"installment_official_website_amount,omitempty"`

	// 分期付款的周期类型。2：月
	InstallmentPeriodType *int32 `json:"installment_period_type,omitempty"`

	// 不固定分期价格场景下，分期金额官网价信息，具体参见表SegmentInstallmentOfficialWebsiteAmount。
	SegmentInstallmentOfficialWebsiteAmounts *[]SegmentInstallmentOfficialWebsiteAmount `json:"segment_installment_official_website_amounts,omitempty"`
}

func (o OfficialWebsiteRatingResultV2) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "OfficialWebsiteRatingResultV2 struct{}"
	}

	return strings.Join([]string{"OfficialWebsiteRatingResultV2", string(data)}, " ")
}
