package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type SegmentInstallmentAmount struct {

	// 分期金额的官网价
	InstallmentOfficialWebsiteAmount *string `json:"installment_official_website_amount,omitempty"`

	// 分期金额的折扣价
	InstallmentOfficialDiscountAmount *string `json:"installment_official_discount_amount,omitempty"`

	// 分期金额的成交价，分期金额的成交价=分期金额的官网价-分期金额的折扣价。
	InstallmentAmount *string `json:"installment_amount,omitempty"`

	// 分段起始周期
	StartPeriod *int32 `json:"start_period,omitempty"`

	// 分段结束周期
	EndPeriod *int32 `json:"end_period,omitempty"`
}

func (o SegmentInstallmentAmount) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SegmentInstallmentAmount struct{}"
	}

	return strings.Join([]string{"SegmentInstallmentAmount", string(data)}, " ")
}
