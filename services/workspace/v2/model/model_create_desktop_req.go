package model

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/utils"

	"errors"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/converter"

	"strings"
)

// CreateDesktopReq 创建桌面请求。
type CreateDesktopReq struct {

	// 云桌面类型。 - DEDICATED：专属桌面，单用户。 - SHARED: 多用户共享桌面。
	DesktopType CreateDesktopReqDesktopType `json:"desktop_type"`

	// 可用分区。将桌面创建到指定的可用分区。
	AvailabilityZone *string `json:"availability_zone,omitempty"`

	// 套餐ID。
	ProductId string `json:"product_id"`

	// console页面购买方式。默认值为custom。  - speed：快速购买。 - custom：自定义购买。
	BuyType *string `json:"buy_type,omitempty"`

	// 镜像类型。默认值为private。  - private：私有镜像。 - gold：公共镜像。
	ImageType *string `json:"image_type,omitempty"`

	// 镜像ID，用于私有镜像创建桌面场景，配合product_id使用。创建桌面时必传。
	ImageId *string `json:"image_id,omitempty"`

	RootVolume *Volume `json:"root_volume"`

	// 数据盘列表。
	DataVolumes *[]Volume `json:"data_volumes,omitempty"`

	// 桌面对应的网卡信息，如果不指定则使用默认网卡。
	Nics *[]Nic `json:"nics,omitempty"`

	// 桌面使用的安全组，如果不指定则默认使用桌面代理中指定的安全组。
	SecurityGroups *[]SecurityGroupIdInfo `json:"security_groups,omitempty"`

	// 创建桌面使用的参数列表。长度为1-100。
	Desktops *[]Desktop `json:"desktops,omitempty"`

	// 搭配size使用，当size为1时代表桌面名，位数1-15，当size大于1时代表桌面名前缀，位数：1-13。
	DesktopName *string `json:"desktop_name,omitempty"`

	// 桌面指定分配的ip地址列表,最小为0，最大为100。
	DesktopIps *[]string `json:"desktop_ips,omitempty"`

	// 创建不分配用户的桌面的个数，和desktops不能同时生效，搭配desktop_name使用。
	Size *int32 `json:"size,omitempty"`

	// 创建成功后是否发送邮件通知桌面用户，默认为true。
	EmailNotification *bool `json:"email_notification,omitempty"`

	// 是否禁用20分钟自动关机定时任务。当创建不分配用户的桌面时，默认会创建20分钟后自动关机的定时任务。 设置为true时跳过该定时任务创建。默认为false。
	DisableScheduledStopVm *bool `json:"disable_scheduled_stop_vm,omitempty"`

	// 企业项目ID，默认\"0。\"
	EnterpriseProjectId *string `json:"enterprise_project_id,omitempty"`

	// CBR资源备份存储库ID，用于绑定备份云桌面。
	BackupVaultId *string `json:"backup_vault_id,omitempty"`

	// CBR资源备份ID，基于备份恢复云桌面。
	BackupId *string `json:"backup_id,omitempty"`

	// OU名称，在对接AD时使用，需提前在AD中创建OU。
	OuName *string `json:"ou_name,omitempty"`

	// 标签列表。
	Tags *[]Tag `json:"tags,omitempty"`

	ApplySharedVpcDedicatedParam *ApplySharedVpcDedicatedParam `json:"apply_shared_vpc_dedicated_param,omitempty"`

	Eip *Eip `json:"eip,omitempty"`

	// 策略id，用于指定生成桌面名称策略，如果指定了桌面名称则优先使用指定的桌面名称。
	DesktopNamePolicyId *string `json:"desktop_name_policy_id,omitempty"`

	// 桌面小时包套餐ID。
	HourPackageProductId *string `json:"hour_package_product_id,omitempty"`

	// 桌面小时包offeringID。
	HourPackageOfferingId *string `json:"hour_package_offering_id,omitempty"`

	// 是否在发放新桌面时，挂载旧桌面磁盘为数据盘
	IfMountOldDesktopDisk *bool `json:"if_mount_old_desktop_disk,omitempty"`

	// 桌面分配的域。
	Domain *string `json:"domain,omitempty"`
}

func (o CreateDesktopReq) String() string {
	data, err := utils.Marshal(o)
	if err != nil {
		return "CreateDesktopReq struct{}"
	}

	return strings.Join([]string{"CreateDesktopReq", string(data)}, " ")
}

type CreateDesktopReqDesktopType struct {
	value string
}

type CreateDesktopReqDesktopTypeEnum struct {
	DEDICATED CreateDesktopReqDesktopType
	SHARED    CreateDesktopReqDesktopType
}

func GetCreateDesktopReqDesktopTypeEnum() CreateDesktopReqDesktopTypeEnum {
	return CreateDesktopReqDesktopTypeEnum{
		DEDICATED: CreateDesktopReqDesktopType{
			value: "DEDICATED",
		},
		SHARED: CreateDesktopReqDesktopType{
			value: "SHARED",
		},
	}
}

func (c CreateDesktopReqDesktopType) Value() string {
	return c.value
}

func (c CreateDesktopReqDesktopType) MarshalJSON() ([]byte, error) {
	return utils.Marshal(c.value)
}

func (c *CreateDesktopReqDesktopType) UnmarshalJSON(b []byte) error {
	myConverter := converter.StringConverterFactory("string")
	if myConverter == nil {
		return errors.New("unsupported StringConverter type: string")
	}

	interf, err := myConverter.CovertStringToInterface(strings.Trim(string(b[:]), "\""))
	if err != nil {
		return err
	}

	if val, ok := interf.(string); ok {
		c.value = val
		return nil
	} else {
		return errors.New("convert enum data to string error")
	}
}
