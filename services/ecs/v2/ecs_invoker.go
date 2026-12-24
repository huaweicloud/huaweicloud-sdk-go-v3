package v2

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/invoker"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/services/ecs/v2/model"
)

type AcceptScheduledEventInvoker struct {
	*invoker.BaseInvoker
}

func (i *AcceptScheduledEventInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *AcceptScheduledEventInvoker) Invoke() (*model.AcceptScheduledEventResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.AcceptScheduledEventResponse), nil
	}
}

type AddServerGroupMemberInvoker struct {
	*invoker.BaseInvoker
}

func (i *AddServerGroupMemberInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *AddServerGroupMemberInvoker) Invoke() (*model.AddServerGroupMemberResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.AddServerGroupMemberResponse), nil
	}
}

type AssociateServerVirtualIpInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *AssociateServerVirtualIpInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *AssociateServerVirtualIpInvoker) Invoke() (*model.AssociateServerVirtualIpResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.AssociateServerVirtualIpResponse), nil
	}
}

type AttachServerVolumeInvoker struct {
	*invoker.BaseInvoker
}

func (i *AttachServerVolumeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *AttachServerVolumeInvoker) Invoke() (*model.AttachServerVolumeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.AttachServerVolumeResponse), nil
	}
}

type BatchAddServerGroupMemberInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *BatchAddServerGroupMemberInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *BatchAddServerGroupMemberInvoker) Invoke() (*model.BatchAddServerGroupMemberResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchAddServerGroupMemberResponse), nil
	}
}

type BatchAddServerNicsInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchAddServerNicsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchAddServerNicsInvoker) Invoke() (*model.BatchAddServerNicsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchAddServerNicsResponse), nil
	}
}

type BatchAttachSharableVolumesInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchAttachSharableVolumesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchAttachSharableVolumesInvoker) Invoke() (*model.BatchAttachSharableVolumesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchAttachSharableVolumesResponse), nil
	}
}

type BatchCreateServerTagsInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchCreateServerTagsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchCreateServerTagsInvoker) Invoke() (*model.BatchCreateServerTagsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchCreateServerTagsResponse), nil
	}
}

type BatchDeleteServerGroupMemberInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *BatchDeleteServerGroupMemberInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *BatchDeleteServerGroupMemberInvoker) Invoke() (*model.BatchDeleteServerGroupMemberResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchDeleteServerGroupMemberResponse), nil
	}
}

type BatchDeleteServerNicsInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchDeleteServerNicsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchDeleteServerNicsInvoker) Invoke() (*model.BatchDeleteServerNicsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchDeleteServerNicsResponse), nil
	}
}

type BatchDeleteServerTagsInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchDeleteServerTagsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchDeleteServerTagsInvoker) Invoke() (*model.BatchDeleteServerTagsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchDeleteServerTagsResponse), nil
	}
}

type BatchDetachVolumesInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchDetachVolumesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchDetachVolumesInvoker) Invoke() (*model.BatchDetachVolumesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchDetachVolumesResponse), nil
	}
}

type BatchRebootServersInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchRebootServersInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchRebootServersInvoker) Invoke() (*model.BatchRebootServersResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchRebootServersResponse), nil
	}
}

type BatchResetServersPasswordInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchResetServersPasswordInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchResetServersPasswordInvoker) Invoke() (*model.BatchResetServersPasswordResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchResetServersPasswordResponse), nil
	}
}

type BatchResizeServersInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchResizeServersInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchResizeServersInvoker) Invoke() (*model.BatchResizeServersResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchResizeServersResponse), nil
	}
}

type BatchStartServersInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchStartServersInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchStartServersInvoker) Invoke() (*model.BatchStartServersResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchStartServersResponse), nil
	}
}

type BatchStopServersInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchStopServersInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchStopServersInvoker) Invoke() (*model.BatchStopServersResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchStopServersResponse), nil
	}
}

type BatchUpdateServersNameInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchUpdateServersNameInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchUpdateServersNameInvoker) Invoke() (*model.BatchUpdateServersNameResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchUpdateServersNameResponse), nil
	}
}

type CancelScheduledEventInvoker struct {
	*invoker.BaseInvoker
}

func (i *CancelScheduledEventInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CancelScheduledEventInvoker) Invoke() (*model.CancelScheduledEventResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CancelScheduledEventResponse), nil
	}
}

type ChangeServerChargeModeInvoker struct {
	*invoker.BaseInvoker
}

func (i *ChangeServerChargeModeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ChangeServerChargeModeInvoker) Invoke() (*model.ChangeServerChargeModeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ChangeServerChargeModeResponse), nil
	}
}

type ChangeServerNetworkInterfaceInvoker struct {
	*invoker.BaseInvoker
}

func (i *ChangeServerNetworkInterfaceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ChangeServerNetworkInterfaceInvoker) Invoke() (*model.ChangeServerNetworkInterfaceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ChangeServerNetworkInterfaceResponse), nil
	}
}

type ChangeServerOsWithCloudInitInvoker struct {
	*invoker.BaseInvoker
}

func (i *ChangeServerOsWithCloudInitInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ChangeServerOsWithCloudInitInvoker) Invoke() (*model.ChangeServerOsWithCloudInitResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ChangeServerOsWithCloudInitResponse), nil
	}
}

type ChangeServerOsWithoutCloudInitInvoker struct {
	*invoker.BaseInvoker
}

func (i *ChangeServerOsWithoutCloudInitInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ChangeServerOsWithoutCloudInitInvoker) Invoke() (*model.ChangeServerOsWithoutCloudInitResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ChangeServerOsWithoutCloudInitResponse), nil
	}
}

type ChangeVpcInvoker struct {
	*invoker.BaseInvoker
}

func (i *ChangeVpcInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ChangeVpcInvoker) Invoke() (*model.ChangeVpcResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ChangeVpcResponse), nil
	}
}

type CreateLaunchTemplateInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateLaunchTemplateInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateLaunchTemplateInvoker) Invoke() (*model.CreateLaunchTemplateResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateLaunchTemplateResponse), nil
	}
}

type CreateLaunchTemplateVersionInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateLaunchTemplateVersionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateLaunchTemplateVersionInvoker) Invoke() (*model.CreateLaunchTemplateVersionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateLaunchTemplateVersionResponse), nil
	}
}

type CreatePostPaidServersInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreatePostPaidServersInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreatePostPaidServersInvoker) Invoke() (*model.CreatePostPaidServersResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreatePostPaidServersResponse), nil
	}
}

type CreateScheduledEventInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateScheduledEventInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateScheduledEventInvoker) Invoke() (*model.CreateScheduledEventResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateScheduledEventResponse), nil
	}
}

type CreateServerGroupInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateServerGroupInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateServerGroupInvoker) Invoke() (*model.CreateServerGroupResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateServerGroupResponse), nil
	}
}

type CreateServersInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateServersInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateServersInvoker) Invoke() (*model.CreateServersResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateServersResponse), nil
	}
}

type DeleteLaunchTemplateVersionsInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteLaunchTemplateVersionsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteLaunchTemplateVersionsInvoker) Invoke() (*model.DeleteLaunchTemplateVersionsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteLaunchTemplateVersionsResponse), nil
	}
}

type DeleteLaunchTemplatesInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteLaunchTemplatesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteLaunchTemplatesInvoker) Invoke() (*model.DeleteLaunchTemplatesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteLaunchTemplatesResponse), nil
	}
}

type DeleteRecycleBinServerInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteRecycleBinServerInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteRecycleBinServerInvoker) Invoke() (*model.DeleteRecycleBinServerResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteRecycleBinServerResponse), nil
	}
}

type DeleteServerGroupInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteServerGroupInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteServerGroupInvoker) Invoke() (*model.DeleteServerGroupResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteServerGroupResponse), nil
	}
}

type DeleteServerGroupMemberInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteServerGroupMemberInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteServerGroupMemberInvoker) Invoke() (*model.DeleteServerGroupMemberResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteServerGroupMemberResponse), nil
	}
}

type DeleteServerMetadataInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteServerMetadataInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteServerMetadataInvoker) Invoke() (*model.DeleteServerMetadataResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteServerMetadataResponse), nil
	}
}

type DeleteServerPasswordInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteServerPasswordInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteServerPasswordInvoker) Invoke() (*model.DeleteServerPasswordResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteServerPasswordResponse), nil
	}
}

type DeleteServersInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteServersInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteServersInvoker) Invoke() (*model.DeleteServersResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteServersResponse), nil
	}
}

type DetachServerVolumeInvoker struct {
	*invoker.BaseInvoker
}

func (i *DetachServerVolumeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DetachServerVolumeInvoker) Invoke() (*model.DetachServerVolumeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DetachServerVolumeResponse), nil
	}
}

type DisassociateServerVirtualIpInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *DisassociateServerVirtualIpInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *DisassociateServerVirtualIpInvoker) Invoke() (*model.DisassociateServerVirtualIpResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DisassociateServerVirtualIpResponse), nil
	}
}

type ExecuteServerDumpInvoker struct {
	*invoker.BaseInvoker
}

func (i *ExecuteServerDumpInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ExecuteServerDumpInvoker) Invoke() (*model.ExecuteServerDumpResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ExecuteServerDumpResponse), nil
	}
}

type ExecuteServerRedeployInvoker struct {
	*invoker.BaseInvoker
}

func (i *ExecuteServerRedeployInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ExecuteServerRedeployInvoker) Invoke() (*model.ExecuteServerRedeployResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ExecuteServerRedeployResponse), nil
	}
}

type ListCloudServersInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListCloudServersInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListCloudServersInvoker) Invoke() (*model.ListCloudServersResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListCloudServersResponse), nil
	}
}

type ListFlavorSellPoliciesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListFlavorSellPoliciesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListFlavorSellPoliciesInvoker) Invoke() (*model.ListFlavorSellPoliciesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListFlavorSellPoliciesResponse), nil
	}
}

type ListFlavorsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListFlavorsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListFlavorsInvoker) Invoke() (*model.ListFlavorsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListFlavorsResponse), nil
	}
}

type ListLaunchTemplateVersionsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListLaunchTemplateVersionsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListLaunchTemplateVersionsInvoker) Invoke() (*model.ListLaunchTemplateVersionsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListLaunchTemplateVersionsResponse), nil
	}
}

type ListRecycleBinServersInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListRecycleBinServersInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListRecycleBinServersInvoker) Invoke() (*model.ListRecycleBinServersResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListRecycleBinServersResponse), nil
	}
}

type ListResizeFlavorsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListResizeFlavorsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListResizeFlavorsInvoker) Invoke() (*model.ListResizeFlavorsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListResizeFlavorsResponse), nil
	}
}

type ListScheduledEventsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListScheduledEventsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListScheduledEventsInvoker) Invoke() (*model.ListScheduledEventsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListScheduledEventsResponse), nil
	}
}

type ListServerAzInfoInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListServerAzInfoInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListServerAzInfoInvoker) Invoke() (*model.ListServerAzInfoResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListServerAzInfoResponse), nil
	}
}

type ListServerBlockDevicesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListServerBlockDevicesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListServerBlockDevicesInvoker) Invoke() (*model.ListServerBlockDevicesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListServerBlockDevicesResponse), nil
	}
}

type ListServerGroupsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListServerGroupsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListServerGroupsInvoker) Invoke() (*model.ListServerGroupsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListServerGroupsResponse), nil
	}
}

type ListServerInterfacesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListServerInterfacesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListServerInterfacesInvoker) Invoke() (*model.ListServerInterfacesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListServerInterfacesResponse), nil
	}
}

type ListServerTagsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListServerTagsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListServerTagsInvoker) Invoke() (*model.ListServerTagsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListServerTagsResponse), nil
	}
}

type ListServerVolumeAttachmentsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListServerVolumeAttachmentsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListServerVolumeAttachmentsInvoker) Invoke() (*model.ListServerVolumeAttachmentsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListServerVolumeAttachmentsResponse), nil
	}
}

type ListServersByTagInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *ListServersByTagInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *ListServersByTagInvoker) Invoke() (*model.ListServersByTagResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListServersByTagResponse), nil
	}
}

type ListServersDetailsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListServersDetailsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListServersDetailsInvoker) Invoke() (*model.ListServersDetailsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListServersDetailsResponse), nil
	}
}

type ListTemplatesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListTemplatesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListTemplatesInvoker) Invoke() (*model.ListTemplatesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListTemplatesResponse), nil
	}
}

type MigrateServerInvoker struct {
	*invoker.BaseInvoker
}

func (i *MigrateServerInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *MigrateServerInvoker) Invoke() (*model.MigrateServerResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.MigrateServerResponse), nil
	}
}

type NovaAssociateSecurityGroupInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaAssociateSecurityGroupInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaAssociateSecurityGroupInvoker) Invoke() (*model.NovaAssociateSecurityGroupResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.NovaAssociateSecurityGroupResponse), nil
	}
}

type NovaAttachInterfaceInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaAttachInterfaceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaAttachInterfaceInvoker) Invoke() (*model.NovaAttachInterfaceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.NovaAttachInterfaceResponse), nil
	}
}

type NovaCreateKeypairInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaCreateKeypairInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaCreateKeypairInvoker) Invoke() (*model.NovaCreateKeypairResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.NovaCreateKeypairResponse), nil
	}
}

type NovaCreateServersInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaCreateServersInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaCreateServersInvoker) Invoke() (*model.NovaCreateServersResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.NovaCreateServersResponse), nil
	}
}

type NovaDeleteKeypairInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaDeleteKeypairInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaDeleteKeypairInvoker) Invoke() (*model.NovaDeleteKeypairResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.NovaDeleteKeypairResponse), nil
	}
}

type NovaDeleteServerInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaDeleteServerInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaDeleteServerInvoker) Invoke() (*model.NovaDeleteServerResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.NovaDeleteServerResponse), nil
	}
}

type NovaDisassociateSecurityGroupInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaDisassociateSecurityGroupInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaDisassociateSecurityGroupInvoker) Invoke() (*model.NovaDisassociateSecurityGroupResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.NovaDisassociateSecurityGroupResponse), nil
	}
}

type NovaListAvailabilityZonesInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaListAvailabilityZonesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaListAvailabilityZonesInvoker) Invoke() (*model.NovaListAvailabilityZonesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.NovaListAvailabilityZonesResponse), nil
	}
}

type NovaListKeypairsInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaListKeypairsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaListKeypairsInvoker) Invoke() (*model.NovaListKeypairsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.NovaListKeypairsResponse), nil
	}
}

type NovaListServerSecurityGroupsInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaListServerSecurityGroupsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaListServerSecurityGroupsInvoker) Invoke() (*model.NovaListServerSecurityGroupsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.NovaListServerSecurityGroupsResponse), nil
	}
}

type NovaListServersInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaListServersInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaListServersInvoker) Invoke() (*model.NovaListServersResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.NovaListServersResponse), nil
	}
}

type NovaListServersDetailsInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaListServersDetailsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaListServersDetailsInvoker) Invoke() (*model.NovaListServersDetailsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.NovaListServersDetailsResponse), nil
	}
}

type NovaShowFlavorExtraSpecsInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaShowFlavorExtraSpecsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaShowFlavorExtraSpecsInvoker) Invoke() (*model.NovaShowFlavorExtraSpecsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.NovaShowFlavorExtraSpecsResponse), nil
	}
}

type NovaShowKeypairInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaShowKeypairInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaShowKeypairInvoker) Invoke() (*model.NovaShowKeypairResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.NovaShowKeypairResponse), nil
	}
}

type NovaShowServerInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaShowServerInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaShowServerInvoker) Invoke() (*model.NovaShowServerResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.NovaShowServerResponse), nil
	}
}

type NovaShowServerInterfaceInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaShowServerInterfaceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *NovaShowServerInterfaceInvoker) Invoke() (*model.NovaShowServerInterfaceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.NovaShowServerInterfaceResponse), nil
	}
}

type RegisterServerMonitorInvoker struct {
	*invoker.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *RegisterServerMonitorInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

// Deprecated: This function is deprecated and will be removed in the future versions.
func (i *RegisterServerMonitorInvoker) Invoke() (*model.RegisterServerMonitorResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.RegisterServerMonitorResponse), nil
	}
}

type ReinstallServerWithCloudInitInvoker struct {
	*invoker.BaseInvoker
}

func (i *ReinstallServerWithCloudInitInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ReinstallServerWithCloudInitInvoker) Invoke() (*model.ReinstallServerWithCloudInitResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ReinstallServerWithCloudInitResponse), nil
	}
}

type ReinstallServerWithoutCloudInitInvoker struct {
	*invoker.BaseInvoker
}

func (i *ReinstallServerWithoutCloudInitInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ReinstallServerWithoutCloudInitInvoker) Invoke() (*model.ReinstallServerWithoutCloudInitResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ReinstallServerWithoutCloudInitResponse), nil
	}
}

type ResetServerPasswordInvoker struct {
	*invoker.BaseInvoker
}

func (i *ResetServerPasswordInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ResetServerPasswordInvoker) Invoke() (*model.ResetServerPasswordResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ResetServerPasswordResponse), nil
	}
}

type ResizePostPaidServerInvoker struct {
	*invoker.BaseInvoker
}

func (i *ResizePostPaidServerInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ResizePostPaidServerInvoker) Invoke() (*model.ResizePostPaidServerResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ResizePostPaidServerResponse), nil
	}
}

type ResizeServerInvoker struct {
	*invoker.BaseInvoker
}

func (i *ResizeServerInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ResizeServerInvoker) Invoke() (*model.ResizeServerResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ResizeServerResponse), nil
	}
}

type RevertRecycleBinServerInvoker struct {
	*invoker.BaseInvoker
}

func (i *RevertRecycleBinServerInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *RevertRecycleBinServerInvoker) Invoke() (*model.RevertRecycleBinServerResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.RevertRecycleBinServerResponse), nil
	}
}

type ShowAppendableVolumeQuotaInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowAppendableVolumeQuotaInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowAppendableVolumeQuotaInvoker) Invoke() (*model.ShowAppendableVolumeQuotaResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowAppendableVolumeQuotaResponse), nil
	}
}

type ShowFlavorCapacityInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowFlavorCapacityInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowFlavorCapacityInvoker) Invoke() (*model.ShowFlavorCapacityResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowFlavorCapacityResponse), nil
	}
}

type ShowMetadataOptionsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowMetadataOptionsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowMetadataOptionsInvoker) Invoke() (*model.ShowMetadataOptionsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowMetadataOptionsResponse), nil
	}
}

type ShowRecycleBinInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowRecycleBinInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowRecycleBinInvoker) Invoke() (*model.ShowRecycleBinResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowRecycleBinResponse), nil
	}
}

type ShowResetPasswordFlagInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowResetPasswordFlagInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowResetPasswordFlagInvoker) Invoke() (*model.ShowResetPasswordFlagResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowResetPasswordFlagResponse), nil
	}
}

type ShowSerialConsoleActionsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowSerialConsoleActionsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowSerialConsoleActionsInvoker) Invoke() (*model.ShowSerialConsoleActionsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowSerialConsoleActionsResponse), nil
	}
}

type ShowServerInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowServerInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowServerInvoker) Invoke() (*model.ShowServerResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowServerResponse), nil
	}
}

type ShowServerAttachableNicNumInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowServerAttachableNicNumInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowServerAttachableNicNumInvoker) Invoke() (*model.ShowServerAttachableNicNumResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowServerAttachableNicNumResponse), nil
	}
}

type ShowServerBlockDeviceInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowServerBlockDeviceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowServerBlockDeviceInvoker) Invoke() (*model.ShowServerBlockDeviceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowServerBlockDeviceResponse), nil
	}
}

type ShowServerConsoleOutputInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowServerConsoleOutputInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowServerConsoleOutputInvoker) Invoke() (*model.ShowServerConsoleOutputResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowServerConsoleOutputResponse), nil
	}
}

type ShowServerGroupInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowServerGroupInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowServerGroupInvoker) Invoke() (*model.ShowServerGroupResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowServerGroupResponse), nil
	}
}

type ShowServerLimitsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowServerLimitsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowServerLimitsInvoker) Invoke() (*model.ShowServerLimitsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowServerLimitsResponse), nil
	}
}

type ShowServerPasswordInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowServerPasswordInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowServerPasswordInvoker) Invoke() (*model.ShowServerPasswordResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowServerPasswordResponse), nil
	}
}

type ShowServerRemoteConsoleInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowServerRemoteConsoleInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowServerRemoteConsoleInvoker) Invoke() (*model.ShowServerRemoteConsoleResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowServerRemoteConsoleResponse), nil
	}
}

type ShowServerTagsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowServerTagsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowServerTagsInvoker) Invoke() (*model.ShowServerTagsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowServerTagsResponse), nil
	}
}

type UpdateLaunchTemplateDefaultVersionInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateLaunchTemplateDefaultVersionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateLaunchTemplateDefaultVersionInvoker) Invoke() (*model.UpdateLaunchTemplateDefaultVersionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateLaunchTemplateDefaultVersionResponse), nil
	}
}

type UpdateMetadataOptionsInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateMetadataOptionsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateMetadataOptionsInvoker) Invoke() (*model.UpdateMetadataOptionsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateMetadataOptionsResponse), nil
	}
}

type UpdateRecycleBinInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateRecycleBinInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateRecycleBinInvoker) Invoke() (*model.UpdateRecycleBinResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateRecycleBinResponse), nil
	}
}

type UpdateRecycleBinPolicyInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateRecycleBinPolicyInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateRecycleBinPolicyInvoker) Invoke() (*model.UpdateRecycleBinPolicyResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateRecycleBinPolicyResponse), nil
	}
}

type UpdateScheduledEventInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateScheduledEventInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateScheduledEventInvoker) Invoke() (*model.UpdateScheduledEventResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateScheduledEventResponse), nil
	}
}

type UpdateSerialConsoleOptionsInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateSerialConsoleOptionsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateSerialConsoleOptionsInvoker) Invoke() (*model.UpdateSerialConsoleOptionsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateSerialConsoleOptionsResponse), nil
	}
}

type UpdateServerInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateServerInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateServerInvoker) Invoke() (*model.UpdateServerResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateServerResponse), nil
	}
}

type UpdateServerAutoTerminateTimeInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateServerAutoTerminateTimeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateServerAutoTerminateTimeInvoker) Invoke() (*model.UpdateServerAutoTerminateTimeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateServerAutoTerminateTimeResponse), nil
	}
}

type UpdateServerBlockDeviceInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateServerBlockDeviceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateServerBlockDeviceInvoker) Invoke() (*model.UpdateServerBlockDeviceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateServerBlockDeviceResponse), nil
	}
}

type UpdateServerInterfaceInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateServerInterfaceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateServerInterfaceInvoker) Invoke() (*model.UpdateServerInterfaceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateServerInterfaceResponse), nil
	}
}

type UpdateServerMetadataInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateServerMetadataInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateServerMetadataInvoker) Invoke() (*model.UpdateServerMetadataResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateServerMetadataResponse), nil
	}
}

type NovaListVersionsInvoker struct {
	*invoker.BaseInvoker
}

func (i *NovaListVersionsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *NovaListVersionsInvoker) Invoke() (*model.NovaListVersionsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.NovaListVersionsResponse), nil
	}
}

type NovaShowVersionInvoker struct {
	*invoker.BaseInvoker
}

func (i *NovaShowVersionInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *NovaShowVersionInvoker) Invoke() (*model.NovaShowVersionResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.NovaShowVersionResponse), nil
	}
}

type ShowJobInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowJobInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowJobInvoker) Invoke() (*model.ShowJobResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowJobResponse), nil
	}
}
