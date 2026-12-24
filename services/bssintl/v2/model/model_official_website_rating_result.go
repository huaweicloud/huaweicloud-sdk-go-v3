package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"
	"github.com/shopspring/decimal"

	"strings"
)

type OfficialWebsiteRatingResult struct {

	// 包年/包月产品的官网价。
	OfficialWebsiteAmount *decimal.Decimal `json:"official_website_amount,omitempty"`

	// 固定分期价格场景下，分期金额的官网价。
	InstallmentOfficialWebsiteAmount *string `json:"installment_official_website_amount,omitempty"`

	// 分期付款的周期类型。 2：月
	InstallmentPeriodType *int32 `json:"installment_period_type,omitempty"`

	// 价格度量单位标识。 1：美元
	MeasureId *int32 `json:"measure_id,omitempty"`

	// 产品询价结果，具体参见PeriodProductOfficialRatingResult。
	ProductRatingResults *[]PeriodProductOfficialRatingResult `json:"product_rating_results,omitempty"`

	// 不固定分期价格场景下，分期金额官网价信息，具体参见表SegmentInstallmentOfficialWebsiteAmount。
	SegmentInstallmentOfficialWebsiteAmounts *[]SegmentInstallmentOfficialWebsiteAmount `json:"segment_installment_official_website_amounts,omitempty"`
}

func (o OfficialWebsiteRatingResult) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "OfficialWebsiteRatingResult struct{}"
	}

	return strings.Join([]string{"OfficialWebsiteRatingResult", string(data)}, " ")
}
