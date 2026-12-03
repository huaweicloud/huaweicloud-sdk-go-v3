package v2

import (
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/invoker"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/services/aics/v2/model"
)

type ListCapacityEvaluationInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListCapacityEvaluationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListCapacityEvaluationInvoker) Invoke() (*model.ListCapacityEvaluationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListCapacityEvaluationResponse), nil
	}
}

type ListClusterCapacityEvaluationInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListClusterCapacityEvaluationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListClusterCapacityEvaluationInvoker) Invoke() (*model.ListClusterCapacityEvaluationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListClusterCapacityEvaluationResponse), nil
	}
}

type ListHyperGroupCapacityEvaluationInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListHyperGroupCapacityEvaluationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListHyperGroupCapacityEvaluationInvoker) Invoke() (*model.ListHyperGroupCapacityEvaluationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListHyperGroupCapacityEvaluationResponse), nil
	}
}

type CreateClusterInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateClusterInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateClusterInvoker) Invoke() (*model.CreateClusterResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateClusterResponse), nil
	}
}

type DeleteClusterInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteClusterInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteClusterInvoker) Invoke() (*model.DeleteClusterResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteClusterResponse), nil
	}
}

type ListClusterStatisticsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListClusterStatisticsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListClusterStatisticsInvoker) Invoke() (*model.ListClusterStatisticsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListClusterStatisticsResponse), nil
	}
}

type ListClustersInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListClustersInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListClustersInvoker) Invoke() (*model.ListClustersResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListClustersResponse), nil
	}
}

type ShowClusterInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowClusterInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowClusterInvoker) Invoke() (*model.ShowClusterResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowClusterResponse), nil
	}
}

type UpdateClusterInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateClusterInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateClusterInvoker) Invoke() (*model.UpdateClusterResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateClusterResponse), nil
	}
}

type ListFeatureConfigsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListFeatureConfigsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListFeatureConfigsInvoker) Invoke() (*model.ListFeatureConfigsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListFeatureConfigsResponse), nil
	}
}

type CreateHyperGroupInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateHyperGroupInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateHyperGroupInvoker) Invoke() (*model.CreateHyperGroupResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateHyperGroupResponse), nil
	}
}

type DeleteHyperGroupInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteHyperGroupInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteHyperGroupInvoker) Invoke() (*model.DeleteHyperGroupResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteHyperGroupResponse), nil
	}
}

type ListHyperGroupsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListHyperGroupsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListHyperGroupsInvoker) Invoke() (*model.ListHyperGroupsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListHyperGroupsResponse), nil
	}
}

type ShowHyperGroupInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowHyperGroupInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowHyperGroupInvoker) Invoke() (*model.ShowHyperGroupResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowHyperGroupResponse), nil
	}
}

type CreateHypernodeInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateHypernodeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateHypernodeInvoker) Invoke() (*model.CreateHypernodeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateHypernodeResponse), nil
	}
}

type DeleteHypernodeInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteHypernodeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteHypernodeInvoker) Invoke() (*model.DeleteHypernodeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteHypernodeResponse), nil
	}
}

type DeleteHypernodeMetadataInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteHypernodeMetadataInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteHypernodeMetadataInvoker) Invoke() (*model.DeleteHypernodeMetadataResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteHypernodeMetadataResponse), nil
	}
}

type ListHypernodesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListHypernodesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListHypernodesInvoker) Invoke() (*model.ListHypernodesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListHypernodesResponse), nil
	}
}

type ShowHypernodeInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowHypernodeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowHypernodeInvoker) Invoke() (*model.ShowHypernodeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowHypernodeResponse), nil
	}
}

type UpdateHypernodeMetadataInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateHypernodeMetadataInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateHypernodeMetadataInvoker) Invoke() (*model.UpdateHypernodeMetadataResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateHypernodeMetadataResponse), nil
	}
}

type CountHypernodesByTagInvoker struct {
	*invoker.BaseInvoker
}

func (i *CountHypernodesByTagInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CountHypernodesByTagInvoker) Invoke() (*model.CountHypernodesByTagResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CountHypernodesByTagResponse), nil
	}
}

type CreateHypernodeTagsInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateHypernodeTagsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateHypernodeTagsInvoker) Invoke() (*model.CreateHypernodeTagsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateHypernodeTagsResponse), nil
	}
}

type DeleteHypernodeTagsInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteHypernodeTagsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteHypernodeTagsInvoker) Invoke() (*model.DeleteHypernodeTagsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteHypernodeTagsResponse), nil
	}
}

type ListHypernodeTagsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListHypernodeTagsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListHypernodeTagsInvoker) Invoke() (*model.ListHypernodeTagsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListHypernodeTagsResponse), nil
	}
}

type ListHypernodesByTagInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListHypernodesByTagInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListHypernodesByTagInvoker) Invoke() (*model.ListHypernodesByTagResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListHypernodesByTagResponse), nil
	}
}

type ListProjectHypernodeTagsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListProjectHypernodeTagsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListProjectHypernodeTagsInvoker) Invoke() (*model.ListProjectHypernodeTagsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListProjectHypernodeTagsResponse), nil
	}
}

type ListHypernodeTypesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListHypernodeTypesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListHypernodeTypesInvoker) Invoke() (*model.ListHypernodeTypesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListHypernodeTypesResponse), nil
	}
}

type ShowHypernodeTypeInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowHypernodeTypeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowHypernodeTypeInvoker) Invoke() (*model.ShowHypernodeTypeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowHypernodeTypeResponse), nil
	}
}

type ListImageHypernodeTypeFamiliesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListImageHypernodeTypeFamiliesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListImageHypernodeTypeFamiliesInvoker) Invoke() (*model.ListImageHypernodeTypeFamiliesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListImageHypernodeTypeFamiliesResponse), nil
	}
}

type ListImageNodeTypesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListImageNodeTypesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListImageNodeTypesInvoker) Invoke() (*model.ListImageNodeTypesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListImageNodeTypesResponse), nil
	}
}

type ListImagesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListImagesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListImagesInvoker) Invoke() (*model.ListImagesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListImagesResponse), nil
	}
}

type AttachNodeInterfaceInvoker struct {
	*invoker.BaseInvoker
}

func (i *AttachNodeInterfaceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *AttachNodeInterfaceInvoker) Invoke() (*model.AttachNodeInterfaceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.AttachNodeInterfaceResponse), nil
	}
}

type AttachNodeVolumeInvoker struct {
	*invoker.BaseInvoker
}

func (i *AttachNodeVolumeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *AttachNodeVolumeInvoker) Invoke() (*model.AttachNodeVolumeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.AttachNodeVolumeResponse), nil
	}
}

type BatchCreateNodesInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchCreateNodesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchCreateNodesInvoker) Invoke() (*model.BatchCreateNodesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchCreateNodesResponse), nil
	}
}

type BatchDeleteNodesInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchDeleteNodesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchDeleteNodesInvoker) Invoke() (*model.BatchDeleteNodesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchDeleteNodesResponse), nil
	}
}

type BatchRebootNodesInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchRebootNodesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchRebootNodesInvoker) Invoke() (*model.BatchRebootNodesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchRebootNodesResponse), nil
	}
}

type BatchReimageNodesInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchReimageNodesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchReimageNodesInvoker) Invoke() (*model.BatchReimageNodesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchReimageNodesResponse), nil
	}
}

type BatchReinstallNodesInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchReinstallNodesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchReinstallNodesInvoker) Invoke() (*model.BatchReinstallNodesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchReinstallNodesResponse), nil
	}
}

type BatchStartNodesInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchStartNodesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchStartNodesInvoker) Invoke() (*model.BatchStartNodesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchStartNodesResponse), nil
	}
}

type BatchStopNodesInvoker struct {
	*invoker.BaseInvoker
}

func (i *BatchStopNodesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BatchStopNodesInvoker) Invoke() (*model.BatchStopNodesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BatchStopNodesResponse), nil
	}
}

type BindNodePublicipInvoker struct {
	*invoker.BaseInvoker
}

func (i *BindNodePublicipInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *BindNodePublicipInvoker) Invoke() (*model.BindNodePublicipResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.BindNodePublicipResponse), nil
	}
}

type DeleteNodeMetadataInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteNodeMetadataInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteNodeMetadataInvoker) Invoke() (*model.DeleteNodeMetadataResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteNodeMetadataResponse), nil
	}
}

type DetachNodeInterfaceInvoker struct {
	*invoker.BaseInvoker
}

func (i *DetachNodeInterfaceInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DetachNodeInterfaceInvoker) Invoke() (*model.DetachNodeInterfaceResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DetachNodeInterfaceResponse), nil
	}
}

type DetachNodeVolumeInvoker struct {
	*invoker.BaseInvoker
}

func (i *DetachNodeVolumeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DetachNodeVolumeInvoker) Invoke() (*model.DetachNodeVolumeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DetachNodeVolumeResponse), nil
	}
}

type ListNodesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListNodesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListNodesInvoker) Invoke() (*model.ListNodesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListNodesResponse), nil
	}
}

type ShowNodeInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowNodeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowNodeInvoker) Invoke() (*model.ShowNodeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowNodeResponse), nil
	}
}

type UnbindNodePublicipInvoker struct {
	*invoker.BaseInvoker
}

func (i *UnbindNodePublicipInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UnbindNodePublicipInvoker) Invoke() (*model.UnbindNodePublicipResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UnbindNodePublicipResponse), nil
	}
}

type UpdateNodeMetadataInvoker struct {
	*invoker.BaseInvoker
}

func (i *UpdateNodeMetadataInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *UpdateNodeMetadataInvoker) Invoke() (*model.UpdateNodeMetadataResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.UpdateNodeMetadataResponse), nil
	}
}

type ListNodeHealthInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListNodeHealthInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListNodeHealthInvoker) Invoke() (*model.ListNodeHealthResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListNodeHealthResponse), nil
	}
}

type ShowNodeHealthSummaryInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowNodeHealthSummaryInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowNodeHealthSummaryInvoker) Invoke() (*model.ShowNodeHealthSummaryResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowNodeHealthSummaryResponse), nil
	}
}

type CountNodesByTagInvoker struct {
	*invoker.BaseInvoker
}

func (i *CountNodesByTagInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CountNodesByTagInvoker) Invoke() (*model.CountNodesByTagResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CountNodesByTagResponse), nil
	}
}

type CreateNodeTagsInvoker struct {
	*invoker.BaseInvoker
}

func (i *CreateNodeTagsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *CreateNodeTagsInvoker) Invoke() (*model.CreateNodeTagsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.CreateNodeTagsResponse), nil
	}
}

type DeleteNodeTagsInvoker struct {
	*invoker.BaseInvoker
}

func (i *DeleteNodeTagsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *DeleteNodeTagsInvoker) Invoke() (*model.DeleteNodeTagsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.DeleteNodeTagsResponse), nil
	}
}

type ListNodeTagsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListNodeTagsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListNodeTagsInvoker) Invoke() (*model.ListNodeTagsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListNodeTagsResponse), nil
	}
}

type ListNodesByTagInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListNodesByTagInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListNodesByTagInvoker) Invoke() (*model.ListNodesByTagResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListNodesByTagResponse), nil
	}
}

type ListProjectNodeTagsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListProjectNodeTagsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListProjectNodeTagsInvoker) Invoke() (*model.ListProjectNodeTagsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListProjectNodeTagsResponse), nil
	}
}

type ListNodeTypesInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListNodeTypesInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListNodeTypesInvoker) Invoke() (*model.ListNodeTypesResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListNodeTypesResponse), nil
	}
}

type ShowNodeTypeInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowNodeTypeInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowNodeTypeInvoker) Invoke() (*model.ShowNodeTypeResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowNodeTypeResponse), nil
	}
}

type ListOperationsInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListOperationsInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListOperationsInvoker) Invoke() (*model.ListOperationsResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListOperationsResponse), nil
	}
}

type ShowOperationInvoker struct {
	*invoker.BaseInvoker
}

func (i *ShowOperationInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ShowOperationInvoker) Invoke() (*model.ShowOperationResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ShowOperationResponse), nil
	}
}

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

type ListSoftwareInvoker struct {
	*invoker.BaseInvoker
}

func (i *ListSoftwareInvoker) GetBaseInvoker() *invoker.BaseInvoker {
	return i.BaseInvoker
}

func (i *ListSoftwareInvoker) Invoke() (*model.ListSoftwareResponse, error) {
	if result, err := i.BaseInvoker.Invoke(); err != nil {
		return nil, err
	} else {
		return result.(*model.ListSoftwareResponse), nil
	}
}
