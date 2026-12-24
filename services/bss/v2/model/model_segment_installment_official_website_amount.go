package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"strings"
)

type SegmentInstallmentOfficialWebsiteAmount struct {

	// 分期金额的官网价
	InstallmentOfficialWebsiteAmount *string `json:"installment_official_website_amount,omitempty"`

	// 分段起始周期
	StartPeriod *int32 `json:"start_period,omitempty"`

	// 分段结束周期
	EndPeriod *int32 `json:"end_period,omitempty"`
}

func (o SegmentInstallmentOfficialWebsiteAmount) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "SegmentInstallmentOfficialWebsiteAmount struct{}"
	}

	return strings.Join([]string{"SegmentInstallmentOfficialWebsiteAmount", string(data)}, " ")
}
