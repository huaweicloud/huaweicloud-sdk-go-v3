package v2

import (
	httpclient "github.com/huaweicloud/huaweicloud-sdk-go-v3/core"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/invoker"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/services/aics/v2/model"
)

type AicsClient struct {
	HcClient *httpclient.HcHttpClient
}

func NewAicsClient(hcClient *httpclient.HcHttpClient) *AicsClient {
	return &AicsClient{HcClient: hcClient}
}

func AicsClientBuilder() *httpclient.HcHttpClientBuilder {
	builder := httpclient.NewHcHttpClientBuilder()
	return builder
}

// ListCapacityEvaluation 查询规格容量评估-ListCapacityEvaluation
//
// 在未创建超节点并准备创建超节点时，用户通过指定可用区ID和规格列表查询对应超节点是否还有容量可供创建。
// node_types和hypernode_types二选一，不可同时传或都不传。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListCapacityEvaluation(request *model.ListCapacityEvaluationRequest) (*model.ListCapacityEvaluationResponse, error) {
	requestDef := GenReqDefForListCapacityEvaluation()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListCapacityEvaluationResponse), nil
	}
}

// ListCapacityEvaluationInvoker 查询规格容量评估-ListCapacityEvaluation
func (c *AicsClient) ListCapacityEvaluationInvoker(request *model.ListCapacityEvaluationRequest) *ListCapacityEvaluationInvoker {
	requestDef := GenReqDefForListCapacityEvaluation()
	return &ListCapacityEvaluationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListClusterCapacityEvaluation 查询集群可售情况--ListClusterCapacityEvaluation
//
// 在集群中需要进行超节点扩容时，用户可通过指定集群ID和规格列表查询对应的超节点是否还有容量可供创建。注意如果集群内没有超节点，请使用capacity-evaluation查询。
// node_types和hypernode_types二选一，不可同时传或都不传。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListClusterCapacityEvaluation(request *model.ListClusterCapacityEvaluationRequest) (*model.ListClusterCapacityEvaluationResponse, error) {
	requestDef := GenReqDefForListClusterCapacityEvaluation()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListClusterCapacityEvaluationResponse), nil
	}
}

// ListClusterCapacityEvaluationInvoker 查询集群可售情况--ListClusterCapacityEvaluation
func (c *AicsClient) ListClusterCapacityEvaluationInvoker(request *model.ListClusterCapacityEvaluationRequest) *ListClusterCapacityEvaluationInvoker {
	requestDef := GenReqDefForListClusterCapacityEvaluation()
	return &ListClusterCapacityEvaluationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListHyperGroupCapacityEvaluation 查询超节点组可售情况--ListHyperGroupCapacityEvaluation
//
// 在超节点组中需要进行超节点扩容时，通过指定超节点组ID和规格列表查询对应超节点是否还有容量可供创建。注意如果超节点组内没有超节点，请使用capacity-evaluation查询。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListHyperGroupCapacityEvaluation(request *model.ListHyperGroupCapacityEvaluationRequest) (*model.ListHyperGroupCapacityEvaluationResponse, error) {
	requestDef := GenReqDefForListHyperGroupCapacityEvaluation()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListHyperGroupCapacityEvaluationResponse), nil
	}
}

// ListHyperGroupCapacityEvaluationInvoker 查询超节点组可售情况--ListHyperGroupCapacityEvaluation
func (c *AicsClient) ListHyperGroupCapacityEvaluationInvoker(request *model.ListHyperGroupCapacityEvaluationRequest) *ListHyperGroupCapacityEvaluationInvoker {
	requestDef := GenReqDefForListHyperGroupCapacityEvaluation()
	return &ListHyperGroupCapacityEvaluationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateCluster 创建集群-CreateCluster
//
// 在系统中创建一个集群。适用于以下场景：当用户需要创建超节点时可以通过此接口创建集群。接口返回集群ID，可以作为创建超节点的参数之一。创建同名集群时接口将返回相应错误信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) CreateCluster(request *model.CreateClusterRequest) (*model.CreateClusterResponse, error) {
	requestDef := GenReqDefForCreateCluster()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateClusterResponse), nil
	}
}

// CreateClusterInvoker 创建集群-CreateCluster
func (c *AicsClient) CreateClusterInvoker(request *model.CreateClusterRequest) *CreateClusterInvoker {
	requestDef := GenReqDefForCreateCluster()
	return &CreateClusterInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteCluster 删除集群-DeleteCluster
//
// 通过集群ID删除用户的集群。适用于以下场景：用户删除超节点资源后，如果不继续使用该集群，可以调用此接口删除。删除前需保证集群下没有任何其他关联资源。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) DeleteCluster(request *model.DeleteClusterRequest) (*model.DeleteClusterResponse, error) {
	requestDef := GenReqDefForDeleteCluster()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteClusterResponse), nil
	}
}

// DeleteClusterInvoker 删除集群-DeleteCluster
func (c *AicsClient) DeleteClusterInvoker(request *model.DeleteClusterRequest) *DeleteClusterInvoker {
	requestDef := GenReqDefForDeleteCluster()
	return &DeleteClusterInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListClusterStatistics 查询集群资源统计-ListClusterStatistics
//
// 批量查询指定集群下的资源统计信息，包括超节点数量、超节点子节点数量、单计算节点数量及故障数量。支持通过集群ID列表进行批量查询。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListClusterStatistics(request *model.ListClusterStatisticsRequest) (*model.ListClusterStatisticsResponse, error) {
	requestDef := GenReqDefForListClusterStatistics()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListClusterStatisticsResponse), nil
	}
}

// ListClusterStatisticsInvoker 查询集群资源统计-ListClusterStatistics
func (c *AicsClient) ListClusterStatisticsInvoker(request *model.ListClusterStatisticsRequest) *ListClusterStatisticsInvoker {
	requestDef := GenReqDefForListClusterStatistics()
	return &ListClusterStatisticsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListClusters 列举集群信息-ListClusters
//
// 获取该用户项目下所有的集群信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListClusters(request *model.ListClustersRequest) (*model.ListClustersResponse, error) {
	requestDef := GenReqDefForListClusters()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListClustersResponse), nil
	}
}

// ListClustersInvoker 列举集群信息-ListClusters
func (c *AicsClient) ListClustersInvoker(request *model.ListClustersRequest) *ListClustersInvoker {
	requestDef := GenReqDefForListClusters()
	return &ListClustersInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowCluster 获取集群详情-ShowCluster
//
// 通过集群ID获取用户的集群详情。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ShowCluster(request *model.ShowClusterRequest) (*model.ShowClusterResponse, error) {
	requestDef := GenReqDefForShowCluster()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowClusterResponse), nil
	}
}

// ShowClusterInvoker 获取集群详情-ShowCluster
func (c *AicsClient) ShowClusterInvoker(request *model.ShowClusterRequest) *ShowClusterInvoker {
	requestDef := GenReqDefForShowCluster()
	return &ShowClusterInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateCluster 更新集群-UpdateCluster
//
// 更新集群名称或描述。支持部分更新，name 和 description 至少传一个。修改名称时校验同 project 下名称不重复。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) UpdateCluster(request *model.UpdateClusterRequest) (*model.UpdateClusterResponse, error) {
	requestDef := GenReqDefForUpdateCluster()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateClusterResponse), nil
	}
}

// UpdateClusterInvoker 更新集群-UpdateCluster
func (c *AicsClient) UpdateClusterInvoker(request *model.UpdateClusterRequest) *UpdateClusterInvoker {
	requestDef := GenReqDefForUpdateCluster()
	return &UpdateClusterInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListFeatureConfigs 查询特性配置列表-ListFeatureConfigs
//
// 此接口主要功能是查询特性配置列表，可以与Console配合加载不同的功能。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListFeatureConfigs(request *model.ListFeatureConfigsRequest) (*model.ListFeatureConfigsResponse, error) {
	requestDef := GenReqDefForListFeatureConfigs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListFeatureConfigsResponse), nil
	}
}

// ListFeatureConfigsInvoker 查询特性配置列表-ListFeatureConfigs
func (c *AicsClient) ListFeatureConfigsInvoker(request *model.ListFeatureConfigsRequest) *ListFeatureConfigsInvoker {
	requestDef := GenReqDefForListFeatureConfigs()
	return &ListFeatureConfigsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateHyperGroup 创建超节点组-CreateHyperGroup
//
// 在指定集群下创建一个超节点组。适用场景：用户需要预先规划多个超节点的通信域。创建同名组（同租户）时返回 409。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) CreateHyperGroup(request *model.CreateHyperGroupRequest) (*model.CreateHyperGroupResponse, error) {
	requestDef := GenReqDefForCreateHyperGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateHyperGroupResponse), nil
	}
}

// CreateHyperGroupInvoker 创建超节点组-CreateHyperGroup
func (c *AicsClient) CreateHyperGroupInvoker(request *model.CreateHyperGroupRequest) *CreateHyperGroupInvoker {
	requestDef := GenReqDefForCreateHyperGroup()
	return &CreateHyperGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteHyperGroup 删除超节点组-DeleteHyperGroup
//
// 通过超节点组ID删除超节点组。组内仍包含超节点时返回 403 Forbidden。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) DeleteHyperGroup(request *model.DeleteHyperGroupRequest) (*model.DeleteHyperGroupResponse, error) {
	requestDef := GenReqDefForDeleteHyperGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteHyperGroupResponse), nil
	}
}

// DeleteHyperGroupInvoker 删除超节点组-DeleteHyperGroup
func (c *AicsClient) DeleteHyperGroupInvoker(request *model.DeleteHyperGroupRequest) *DeleteHyperGroupInvoker {
	requestDef := GenReqDefForDeleteHyperGroup()
	return &DeleteHyperGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListHyperGroups 查询超节点组列表-ListHyperGroups
//
// 查询指定项目下的超节点组列表，支持通过id和cluster_id筛选，支持分页。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListHyperGroups(request *model.ListHyperGroupsRequest) (*model.ListHyperGroupsResponse, error) {
	requestDef := GenReqDefForListHyperGroups()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListHyperGroupsResponse), nil
	}
}

// ListHyperGroupsInvoker 查询超节点组列表-ListHyperGroups
func (c *AicsClient) ListHyperGroupsInvoker(request *model.ListHyperGroupsRequest) *ListHyperGroupsInvoker {
	requestDef := GenReqDefForListHyperGroups()
	return &ListHyperGroupsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowHyperGroup 获取超节点组详情-ShowHyperGroup
//
// 通过超节点组ID获取超节点组详情。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ShowHyperGroup(request *model.ShowHyperGroupRequest) (*model.ShowHyperGroupResponse, error) {
	requestDef := GenReqDefForShowHyperGroup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowHyperGroupResponse), nil
	}
}

// ShowHyperGroupInvoker 获取超节点组详情-ShowHyperGroup
func (c *AicsClient) ShowHyperGroupInvoker(request *model.ShowHyperGroupRequest) *ShowHyperGroupInvoker {
	requestDef := GenReqDefForShowHyperGroup()
	return &ShowHyperGroupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateHypernode 创建超节点-CreateHypernode
//
// 创建超节点。适用于以下场景：用户需要一次性创建多台同规格超节点计算资源时，可通过此接口批量创建。创建前需确保已创建集群或超节点组。
// 包周期创建返回订单ID，可通过订单ID在CBC控制台查看订单详情。按需创建无CBC订单号，响应不返回order_id，仅返回batch_id。
// 当成功发放数量低于1时，整体失败并退款。
// 超节点的登录鉴权方式包括两种：密钥对、密码。为安全起见，推荐使用密钥对方式。 - 密钥对 指使用密钥对作为超节点的鉴权方式。 接口调用方法：使用keypair_name字段，指定超节点登录时使用的密钥文件。 - 密码 指使用设置初始密码方式作为超节点的鉴权方式，此时，您可以通过用户名密码方式登录超节点，Linux操作系统时为root用户的初始密码。 接口调用方法：使用admin_password字段，指定管理员账号的初始登录密码。 对于镜像已安装Cloud-init的Linux云服务器，如果需要使用密文密码，可以使用user_data字段进行密码注入。 (user_data字段和admin_password字段互斥，不能同时传入。) - 镜像密码 使用Linux操作系统私有镜像创建云服务器，支持使用私有镜像的密码。 接口调用方法：使用预设密码的私有镜像，无需指定keypair_name、admin_password字段。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) CreateHypernode(request *model.CreateHypernodeRequest) (*model.CreateHypernodeResponse, error) {
	requestDef := GenReqDefForCreateHypernode()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateHypernodeResponse), nil
	}
}

// CreateHypernodeInvoker 创建超节点-CreateHypernode
func (c *AicsClient) CreateHypernodeInvoker(request *model.CreateHypernodeRequest) *CreateHypernodeInvoker {
	requestDef := GenReqDefForCreateHypernode()
	return &CreateHypernodeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteHypernode 删除按需超节点-DeleteHypernode
//
// 删除按需超节点。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) DeleteHypernode(request *model.DeleteHypernodeRequest) (*model.DeleteHypernodeResponse, error) {
	requestDef := GenReqDefForDeleteHypernode()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteHypernodeResponse), nil
	}
}

// DeleteHypernodeInvoker 删除按需超节点-DeleteHypernode
func (c *AicsClient) DeleteHypernodeInvoker(request *model.DeleteHypernodeRequest) *DeleteHypernodeInvoker {
	requestDef := GenReqDefForDeleteHypernode()
	return &DeleteHypernodeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteHypernodeMetadata 删除超节点元数据-DeleteHypernodeMetadata
//
// 删除超节点的指定元数据key。超节点存在但key不存在时静默返回204。
// 不允许删除黑名单中的key或以_sys_开头的key。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) DeleteHypernodeMetadata(request *model.DeleteHypernodeMetadataRequest) (*model.DeleteHypernodeMetadataResponse, error) {
	requestDef := GenReqDefForDeleteHypernodeMetadata()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteHypernodeMetadataResponse), nil
	}
}

// DeleteHypernodeMetadataInvoker 删除超节点元数据-DeleteHypernodeMetadata
func (c *AicsClient) DeleteHypernodeMetadataInvoker(request *model.DeleteHypernodeMetadataRequest) *DeleteHypernodeMetadataInvoker {
	requestDef := GenReqDefForDeleteHypernodeMetadata()
	return &DeleteHypernodeMetadataInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListHypernodes 列举超节点信息-ListHypernodes
//
// 获取该用户项目下所有的超节点信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListHypernodes(request *model.ListHypernodesRequest) (*model.ListHypernodesResponse, error) {
	requestDef := GenReqDefForListHypernodes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListHypernodesResponse), nil
	}
}

// ListHypernodesInvoker 列举超节点信息-ListHypernodes
func (c *AicsClient) ListHypernodesInvoker(request *model.ListHypernodesRequest) *ListHypernodesInvoker {
	requestDef := GenReqDefForListHypernodes()
	return &ListHypernodesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowHypernode 查询超节点详情-ShowHypernode
//
// 通过超节点ID获取超节点详情。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ShowHypernode(request *model.ShowHypernodeRequest) (*model.ShowHypernodeResponse, error) {
	requestDef := GenReqDefForShowHypernode()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowHypernodeResponse), nil
	}
}

// ShowHypernodeInvoker 查询超节点详情-ShowHypernode
func (c *AicsClient) ShowHypernodeInvoker(request *model.ShowHypernodeRequest) *ShowHypernodeInvoker {
	requestDef := GenReqDefForShowHypernode()
	return &ShowHypernodeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateHypernodeMetadata 更新超节点元数据-UpdateHypernodeMetadata
//
// 更新超节点元数据。已存在的key更新value，不存在的key新增（非全量替换）。
// 单次请求最多10个键值对，更新后metadata总数不能超过80。
// 不允许传入黑名单中的key或以_sys_开头的key。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) UpdateHypernodeMetadata(request *model.UpdateHypernodeMetadataRequest) (*model.UpdateHypernodeMetadataResponse, error) {
	requestDef := GenReqDefForUpdateHypernodeMetadata()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateHypernodeMetadataResponse), nil
	}
}

// UpdateHypernodeMetadataInvoker 更新超节点元数据-UpdateHypernodeMetadata
func (c *AicsClient) UpdateHypernodeMetadataInvoker(request *model.UpdateHypernodeMetadataRequest) *UpdateHypernodeMetadataInvoker {
	requestDef := GenReqDefForUpdateHypernodeMetadata()
	return &UpdateHypernodeMetadataInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CountHypernodesByTag 按标签条件统计超节点数量-CountHypernodesByTag
//
// 按标签条件统计超节点数量接口，用于根据标签、资源名称或资源 ID 等组合条件，统计指定项目下符合条件的超节点实例总数。
// 该接口适用于以下场景：仅需获取匹配资源数量、无需分页列表时的快速统计。请求体过滤条件与按标签分页查询超节点列表接口相同。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) CountHypernodesByTag(request *model.CountHypernodesByTagRequest) (*model.CountHypernodesByTagResponse, error) {
	requestDef := GenReqDefForCountHypernodesByTag()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CountHypernodesByTagResponse), nil
	}
}

// CountHypernodesByTagInvoker 按标签条件统计超节点数量-CountHypernodesByTag
func (c *AicsClient) CountHypernodesByTagInvoker(request *model.CountHypernodesByTagRequest) *CountHypernodesByTagInvoker {
	requestDef := GenReqDefForCountHypernodesByTag()
	return &CountHypernodesByTagInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateHypernodeTags 创建或覆盖超节点标签-CreateHypernodeTags
//
// 创建或覆盖超节点标签接口，用于为指定超节点实例批量创建或覆盖用户标签。若标签键已存在则更新其取值，若不存在则新增标签。
// 该接口适用于以下场景：为超节点打标签以便分类管理、批量更新已有标签取值等。单次请求中标签键不可重复，单资源用户标签数量上限为 20 个。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) CreateHypernodeTags(request *model.CreateHypernodeTagsRequest) (*model.CreateHypernodeTagsResponse, error) {
	requestDef := GenReqDefForCreateHypernodeTags()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateHypernodeTagsResponse), nil
	}
}

// CreateHypernodeTagsInvoker 创建或覆盖超节点标签-CreateHypernodeTags
func (c *AicsClient) CreateHypernodeTagsInvoker(request *model.CreateHypernodeTagsRequest) *CreateHypernodeTagsInvoker {
	requestDef := GenReqDefForCreateHypernodeTags()
	return &CreateHypernodeTagsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteHypernodeTags 删除超节点标签-DeleteHypernodeTags
//
// 删除超节点标签接口，用于为指定超节点实例批量删除用户标签，按请求体中的标签键删除对应标签。
// 该接口适用于以下场景：清理不再使用的标签、批量解绑标签等。若待删除的标签不存在，接口仍返回成功（幂等）；删除场景仅校验标签键非空。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) DeleteHypernodeTags(request *model.DeleteHypernodeTagsRequest) (*model.DeleteHypernodeTagsResponse, error) {
	requestDef := GenReqDefForDeleteHypernodeTags()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteHypernodeTagsResponse), nil
	}
}

// DeleteHypernodeTagsInvoker 删除超节点标签-DeleteHypernodeTags
func (c *AicsClient) DeleteHypernodeTagsInvoker(request *model.DeleteHypernodeTagsRequest) *DeleteHypernodeTagsInvoker {
	requestDef := GenReqDefForDeleteHypernodeTags()
	return &DeleteHypernodeTagsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListHypernodeTags 查询超节点标签-ListHypernodeTags
//
// 查询超节点标签接口，用于获取指定超节点实例上已绑定的全部用户标签。
// 该接口适用于以下场景：查看单个超节点的标签详情、标签变更前的核对等。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListHypernodeTags(request *model.ListHypernodeTagsRequest) (*model.ListHypernodeTagsResponse, error) {
	requestDef := GenReqDefForListHypernodeTags()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListHypernodeTagsResponse), nil
	}
}

// ListHypernodeTagsInvoker 查询超节点标签-ListHypernodeTags
func (c *AicsClient) ListHypernodeTagsInvoker(request *model.ListHypernodeTagsRequest) *ListHypernodeTagsInvoker {
	requestDef := GenReqDefForListHypernodeTags()
	return &ListHypernodeTagsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListHypernodesByTag 按标签条件分页查询超节点列表-ListHypernodesByTag
//
// 按标签条件分页查询超节点列表接口，用于根据标签、资源名称或资源 ID 等组合条件，分页查询指定项目下符合条件的超节点实例列表。
// 该接口适用于以下场景：控制台按标签筛选超节点、导出满足条件的资源清单等。请求体过滤条件与统计接口相同，分页通过 query 参数 limit、offset 控制。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListHypernodesByTag(request *model.ListHypernodesByTagRequest) (*model.ListHypernodesByTagResponse, error) {
	requestDef := GenReqDefForListHypernodesByTag()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListHypernodesByTagResponse), nil
	}
}

// ListHypernodesByTagInvoker 按标签条件分页查询超节点列表-ListHypernodesByTag
func (c *AicsClient) ListHypernodesByTagInvoker(request *model.ListHypernodesByTagRequest) *ListHypernodesByTagInvoker {
	requestDef := GenReqDefForListHypernodesByTag()
	return &ListHypernodesByTagInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListProjectHypernodeTags 查询项目下超节点已使用的标签-ListProjectHypernodeTags
//
// 查询项目下超节点已使用标签接口，用于获取指定项目中所有超节点资源已绑定的标签，并按标签键聚合返回各键下出现过的取值集合。
// 该接口适用于以下场景：控制台标签输入联想、查看项目内标签使用情况、配置标签策略前的标签盘点等。
// 查询完成后，将返回标签键列表及每个键对应的取值去重集合。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListProjectHypernodeTags(request *model.ListProjectHypernodeTagsRequest) (*model.ListProjectHypernodeTagsResponse, error) {
	requestDef := GenReqDefForListProjectHypernodeTags()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListProjectHypernodeTagsResponse), nil
	}
}

// ListProjectHypernodeTagsInvoker 查询项目下超节点已使用的标签-ListProjectHypernodeTags
func (c *AicsClient) ListProjectHypernodeTagsInvoker(request *model.ListProjectHypernodeTagsRequest) *ListProjectHypernodeTagsInvoker {
	requestDef := GenReqDefForListProjectHypernodeTags()
	return &ListProjectHypernodeTagsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListHypernodeTypes 查询超节点规格列表-ListHypernodeTypes
//
// 查询指定项目下当前用户可见的超节点规格列表，仅返回有权限访问的规格。
// 接口保障最终一致性。该接口为公开接口，需要用户Token鉴权。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListHypernodeTypes(request *model.ListHypernodeTypesRequest) (*model.ListHypernodeTypesResponse, error) {
	requestDef := GenReqDefForListHypernodeTypes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListHypernodeTypesResponse), nil
	}
}

// ListHypernodeTypesInvoker 查询超节点规格列表-ListHypernodeTypes
func (c *AicsClient) ListHypernodeTypesInvoker(request *model.ListHypernodeTypesRequest) *ListHypernodeTypesInvoker {
	requestDef := GenReqDefForListHypernodeTypes()
	return &ListHypernodeTypesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowHypernodeType 查询超节点规格详情-ShowHypernodeType
//
// 查询指定超节点规格的详细信息，仅返回当前用户有权限访问的规格。
// 接口保障强一致性。该接口为公开接口，需要用户Token鉴权。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ShowHypernodeType(request *model.ShowHypernodeTypeRequest) (*model.ShowHypernodeTypeResponse, error) {
	requestDef := GenReqDefForShowHypernodeType()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowHypernodeTypeResponse), nil
	}
}

// ShowHypernodeTypeInvoker 查询超节点规格详情-ShowHypernodeType
func (c *AicsClient) ShowHypernodeTypeInvoker(request *model.ShowHypernodeTypeRequest) *ShowHypernodeTypeInvoker {
	requestDef := GenReqDefForShowHypernodeType()
	return &ShowHypernodeTypeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListImageHypernodeTypeFamilies 查询镜像规格族-ListImageHypernodeTypeFamilies
//
// 查询指定镜像支持的超节点规格族列表。
// 该接口适用于以下场景：当用户需要了解某个镜像支持哪些超节点规格族时，可通过此接口查询。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListImageHypernodeTypeFamilies(request *model.ListImageHypernodeTypeFamiliesRequest) (*model.ListImageHypernodeTypeFamiliesResponse, error) {
	requestDef := GenReqDefForListImageHypernodeTypeFamilies()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListImageHypernodeTypeFamiliesResponse), nil
	}
}

// ListImageHypernodeTypeFamiliesInvoker 查询镜像规格族-ListImageHypernodeTypeFamilies
func (c *AicsClient) ListImageHypernodeTypeFamiliesInvoker(request *model.ListImageHypernodeTypeFamiliesRequest) *ListImageHypernodeTypeFamiliesInvoker {
	requestDef := GenReqDefForListImageHypernodeTypeFamilies()
	return &ListImageHypernodeTypeFamiliesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListImageNodeTypes 查询镜像节点规格-ListImageNodeTypes
//
// 查询指定镜像支持的节点规格列表。
// 该接口适用于以下场景：当用户需要了解某个镜像支持哪些节点规格时，可通过此接口查询。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListImageNodeTypes(request *model.ListImageNodeTypesRequest) (*model.ListImageNodeTypesResponse, error) {
	requestDef := GenReqDefForListImageNodeTypes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListImageNodeTypesResponse), nil
	}
}

// ListImageNodeTypesInvoker 查询镜像节点规格-ListImageNodeTypes
func (c *AicsClient) ListImageNodeTypesInvoker(request *model.ListImageNodeTypesRequest) *ListImageNodeTypesInvoker {
	requestDef := GenReqDefForListImageNodeTypes()
	return &ListImageNodeTypesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListImages 查询镜像列表-ListImages
//
// 查询支持的镜像列表接口用于根据指定条件分页查询满足条件的所有镜像(不包含私有镜像)。
// 该接口适用于以下场景：当用户需要查找特定镜像或选择合适的镜像版本进行部署时，可通过此接口获取符合条件的镜像列表。
// 使用该接口的前提条件是镜像仓库已存在且用户具有访问权限。查询操作完成后，将返回满足条件的镜像列表，包括IMS镜像ID、名称、架构、状态等。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListImages(request *model.ListImagesRequest) (*model.ListImagesResponse, error) {
	requestDef := GenReqDefForListImages()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListImagesResponse), nil
	}
}

// ListImagesInvoker 查询镜像列表-ListImages
func (c *AicsClient) ListImagesInvoker(request *model.ListImagesRequest) *ListImagesInvoker {
	requestDef := GenReqDefForListImages()
	return &ListImagesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// AttachNodeInterface 节点绑定VPC网卡-AttachNodeInterface
//
// 节点绑定VPC网卡
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) AttachNodeInterface(request *model.AttachNodeInterfaceRequest) (*model.AttachNodeInterfaceResponse, error) {
	requestDef := GenReqDefForAttachNodeInterface()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.AttachNodeInterfaceResponse), nil
	}
}

// AttachNodeInterfaceInvoker 节点绑定VPC网卡-AttachNodeInterface
func (c *AicsClient) AttachNodeInterfaceInvoker(request *model.AttachNodeInterfaceRequest) *AttachNodeInterfaceInvoker {
	requestDef := GenReqDefForAttachNodeInterface()
	return &AttachNodeInterfaceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// AttachNodeVolume 节点绑定磁盘-AttachNodeVolume
//
// 节点绑定磁盘
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) AttachNodeVolume(request *model.AttachNodeVolumeRequest) (*model.AttachNodeVolumeResponse, error) {
	requestDef := GenReqDefForAttachNodeVolume()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.AttachNodeVolumeResponse), nil
	}
}

// AttachNodeVolumeInvoker 节点绑定磁盘-AttachNodeVolume
func (c *AicsClient) AttachNodeVolumeInvoker(request *model.AttachNodeVolumeRequest) *AttachNodeVolumeInvoker {
	requestDef := GenReqDefForAttachNodeVolume()
	return &AttachNodeVolumeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchCreateNodes 批量创建节点-BatchCreateNodes
//
// 批量创建节点。适用于以下场景：用户需要创建独立的节点时，可通过此接口创建。
// 节点不隶属于任何超节点。
// 支持批量创建。包周期创建返回订单ID，可通过订单ID在CBC控制台查看订单详情。按需创建无CBC订单号，响应不返回order_id，仅返回batch_id。
// 节点的登录鉴权方式包括两种：密钥对、密码。为安全起见，推荐使用密钥对方式。 - 密钥对 指使用密钥对作为节点的鉴权方式。 接口调用方法：使用keypair_name字段，指定节点登录时使用的密钥文件。 - 密码 指使用设置初始密码方式作为节点的鉴权方式，此时，您可以通过用户名密码方式登录节点，Linux操作系统时为root用户的初始密码。 接口调用方法：使用admin_password字段，指定管理员账号的初始登录密码。 对于镜像已安装Cloud-init的Linux云服务器，如果需要使用密文密码，可以使用user_data字段进行密码注入。 (user_data字段和admin_password字段互斥，不能同时传入。) - 镜像密码 使用Linux操作系统私有镜像创建云服务器，支持使用私有镜像的密码。 接口调用方法：使用预设密码的私有镜像，无需指定keypair_name、admin_password字段。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) BatchCreateNodes(request *model.BatchCreateNodesRequest) (*model.BatchCreateNodesResponse, error) {
	requestDef := GenReqDefForBatchCreateNodes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchCreateNodesResponse), nil
	}
}

// BatchCreateNodesInvoker 批量创建节点-BatchCreateNodes
func (c *AicsClient) BatchCreateNodesInvoker(request *model.BatchCreateNodesRequest) *BatchCreateNodesInvoker {
	requestDef := GenReqDefForBatchCreateNodes()
	return &BatchCreateNodesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchDeleteNodes 批量删除按需节点-BatchDeleteNodes
//
// 批量删除按需（postPaid）独立节点，独立节点不隶属于任何超节点。
// status为ERROR/STARTING/STOPPING/REBOOTING/RUNNING/STOPPED允许删除，status为REIMAGING/REINSTALLING/TERMINATING并且携带status_reason时允许删除，其余状态不可删除。
// 单次最多删除50个节点。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) BatchDeleteNodes(request *model.BatchDeleteNodesRequest) (*model.BatchDeleteNodesResponse, error) {
	requestDef := GenReqDefForBatchDeleteNodes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchDeleteNodesResponse), nil
	}
}

// BatchDeleteNodesInvoker 批量删除按需节点-BatchDeleteNodes
func (c *AicsClient) BatchDeleteNodesInvoker(request *model.BatchDeleteNodesRequest) *BatchDeleteNodesInvoker {
	requestDef := GenReqDefForBatchDeleteNodes()
	return &BatchDeleteNodesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchRebootNodes 节点批量重启-BatchRebootNodes
//
// 节点批量重启
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) BatchRebootNodes(request *model.BatchRebootNodesRequest) (*model.BatchRebootNodesResponse, error) {
	requestDef := GenReqDefForBatchRebootNodes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchRebootNodesResponse), nil
	}
}

// BatchRebootNodesInvoker 节点批量重启-BatchRebootNodes
func (c *AicsClient) BatchRebootNodesInvoker(request *model.BatchRebootNodesRequest) *BatchRebootNodesInvoker {
	requestDef := GenReqDefForBatchRebootNodes()
	return &BatchRebootNodesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchReimageNodes 节点批量切换操作系统-BatchReimageNodes
//
// 节点批量切换操作系统
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) BatchReimageNodes(request *model.BatchReimageNodesRequest) (*model.BatchReimageNodesResponse, error) {
	requestDef := GenReqDefForBatchReimageNodes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchReimageNodesResponse), nil
	}
}

// BatchReimageNodesInvoker 节点批量切换操作系统-BatchReimageNodes
func (c *AicsClient) BatchReimageNodesInvoker(request *model.BatchReimageNodesRequest) *BatchReimageNodesInvoker {
	requestDef := GenReqDefForBatchReimageNodes()
	return &BatchReimageNodesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchReinstallNodes 节点批量重装操作系统-BatchReinstallNodes
//
// 节点批量重装操作系统
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) BatchReinstallNodes(request *model.BatchReinstallNodesRequest) (*model.BatchReinstallNodesResponse, error) {
	requestDef := GenReqDefForBatchReinstallNodes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchReinstallNodesResponse), nil
	}
}

// BatchReinstallNodesInvoker 节点批量重装操作系统-BatchReinstallNodes
func (c *AicsClient) BatchReinstallNodesInvoker(request *model.BatchReinstallNodesRequest) *BatchReinstallNodesInvoker {
	requestDef := GenReqDefForBatchReinstallNodes()
	return &BatchReinstallNodesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchStartNodes 节点批量开机--BatchStartNodes
//
// 节点批量开机
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) BatchStartNodes(request *model.BatchStartNodesRequest) (*model.BatchStartNodesResponse, error) {
	requestDef := GenReqDefForBatchStartNodes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchStartNodesResponse), nil
	}
}

// BatchStartNodesInvoker 节点批量开机--BatchStartNodes
func (c *AicsClient) BatchStartNodesInvoker(request *model.BatchStartNodesRequest) *BatchStartNodesInvoker {
	requestDef := GenReqDefForBatchStartNodes()
	return &BatchStartNodesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BatchStopNodes 节点批量关机-BatchStopNodes
//
// 节点批量关机接口
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) BatchStopNodes(request *model.BatchStopNodesRequest) (*model.BatchStopNodesResponse, error) {
	requestDef := GenReqDefForBatchStopNodes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BatchStopNodesResponse), nil
	}
}

// BatchStopNodesInvoker 节点批量关机-BatchStopNodes
func (c *AicsClient) BatchStopNodesInvoker(request *model.BatchStopNodesRequest) *BatchStopNodesInvoker {
	requestDef := GenReqDefForBatchStopNodes()
	return &BatchStopNodesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// BindNodePublicip 节点绑定EIP-BindNodePublicip
//
// 节点绑定弹性公网IP
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) BindNodePublicip(request *model.BindNodePublicipRequest) (*model.BindNodePublicipResponse, error) {
	requestDef := GenReqDefForBindNodePublicip()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.BindNodePublicipResponse), nil
	}
}

// BindNodePublicipInvoker 节点绑定EIP-BindNodePublicip
func (c *AicsClient) BindNodePublicipInvoker(request *model.BindNodePublicipRequest) *BindNodePublicipInvoker {
	requestDef := GenReqDefForBindNodePublicip()
	return &BindNodePublicipInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteNodeMetadata 删除节点元数据-DeleteNodeMetadata
//
// 删除节点的指定元数据key。节点存在但key不存在时静默返回204。
// 不允许删除系统保留key或以_sys_开头的key。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) DeleteNodeMetadata(request *model.DeleteNodeMetadataRequest) (*model.DeleteNodeMetadataResponse, error) {
	requestDef := GenReqDefForDeleteNodeMetadata()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteNodeMetadataResponse), nil
	}
}

// DeleteNodeMetadataInvoker 删除节点元数据-DeleteNodeMetadata
func (c *AicsClient) DeleteNodeMetadataInvoker(request *model.DeleteNodeMetadataRequest) *DeleteNodeMetadataInvoker {
	requestDef := GenReqDefForDeleteNodeMetadata()
	return &DeleteNodeMetadataInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DetachNodeInterface 节点解绑VPC网卡-DetachNodeInterface
//
// 节点解绑VPC网卡
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) DetachNodeInterface(request *model.DetachNodeInterfaceRequest) (*model.DetachNodeInterfaceResponse, error) {
	requestDef := GenReqDefForDetachNodeInterface()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DetachNodeInterfaceResponse), nil
	}
}

// DetachNodeInterfaceInvoker 节点解绑VPC网卡-DetachNodeInterface
func (c *AicsClient) DetachNodeInterfaceInvoker(request *model.DetachNodeInterfaceRequest) *DetachNodeInterfaceInvoker {
	requestDef := GenReqDefForDetachNodeInterface()
	return &DetachNodeInterfaceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DetachNodeVolume 节点解绑磁盘-DetachNodeVolume
//
// 节点解绑磁盘
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) DetachNodeVolume(request *model.DetachNodeVolumeRequest) (*model.DetachNodeVolumeResponse, error) {
	requestDef := GenReqDefForDetachNodeVolume()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DetachNodeVolumeResponse), nil
	}
}

// DetachNodeVolumeInvoker 节点解绑磁盘-DetachNodeVolume
func (c *AicsClient) DetachNodeVolumeInvoker(request *model.DetachNodeVolumeRequest) *DetachNodeVolumeInvoker {
	requestDef := GenReqDefForDetachNodeVolume()
	return &DetachNodeVolumeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListNodes 查询用户节点列表--ListNodes
//
// 分页查询用户节点列表，注意：如果节点status_reason不为空，说明节点对应操作失败
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListNodes(request *model.ListNodesRequest) (*model.ListNodesResponse, error) {
	requestDef := GenReqDefForListNodes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListNodesResponse), nil
	}
}

// ListNodesInvoker 查询用户节点列表--ListNodes
func (c *AicsClient) ListNodesInvoker(request *model.ListNodesRequest) *ListNodesInvoker {
	requestDef := GenReqDefForListNodes()
	return &ListNodesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowNode 查询节点服务器-ShowNode
//
// 根据节点ID查询节点服务器详情，注意：如果节点status_reason不为空，说明节点对应操作失败
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ShowNode(request *model.ShowNodeRequest) (*model.ShowNodeResponse, error) {
	requestDef := GenReqDefForShowNode()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowNodeResponse), nil
	}
}

// ShowNodeInvoker 查询节点服务器-ShowNode
func (c *AicsClient) ShowNodeInvoker(request *model.ShowNodeRequest) *ShowNodeInvoker {
	requestDef := GenReqDefForShowNode()
	return &ShowNodeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UnbindNodePublicip 节点解绑EIP-UnbindNodePublicip
//
// 节点解绑弹性公网IP
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) UnbindNodePublicip(request *model.UnbindNodePublicipRequest) (*model.UnbindNodePublicipResponse, error) {
	requestDef := GenReqDefForUnbindNodePublicip()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UnbindNodePublicipResponse), nil
	}
}

// UnbindNodePublicipInvoker 节点解绑EIP-UnbindNodePublicip
func (c *AicsClient) UnbindNodePublicipInvoker(request *model.UnbindNodePublicipRequest) *UnbindNodePublicipInvoker {
	requestDef := GenReqDefForUnbindNodePublicip()
	return &UnbindNodePublicipInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateNodeMetadata 更新节点元数据-UpdateNodeMetadata
//
// 更新节点元数据。已存在的key更新value，不存在的key新增（非全量替换）。
// 单次请求最多10个键值对，更新后metadata总数不能超过80。
// 不允许使用系统保留key或以_sys_开头的key。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) UpdateNodeMetadata(request *model.UpdateNodeMetadataRequest) (*model.UpdateNodeMetadataResponse, error) {
	requestDef := GenReqDefForUpdateNodeMetadata()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateNodeMetadataResponse), nil
	}
}

// UpdateNodeMetadataInvoker 更新节点元数据-UpdateNodeMetadata
func (c *AicsClient) UpdateNodeMetadataInvoker(request *model.UpdateNodeMetadataRequest) *UpdateNodeMetadataInvoker {
	requestDef := GenReqDefForUpdateNodeMetadata()
	return &UpdateNodeMetadataInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListNodeHealth 查询节点健康状态列表-ListNodeHealth
//
// 分页查询指定集群下节点的健康状态列表。
// 支持通过 hypernode_id 或 node_category 筛选节点。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListNodeHealth(request *model.ListNodeHealthRequest) (*model.ListNodeHealthResponse, error) {
	requestDef := GenReqDefForListNodeHealth()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListNodeHealthResponse), nil
	}
}

// ListNodeHealthInvoker 查询节点健康状态列表-ListNodeHealth
func (c *AicsClient) ListNodeHealthInvoker(request *model.ListNodeHealthRequest) *ListNodeHealthInvoker {
	requestDef := GenReqDefForListNodeHealth()
	return &ListNodeHealthInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowNodeHealthSummary 查询节点健康状态统计-ShowNodeHealthSummary
//
// 查询节点健康状态统计，按健康状态分组返回节点数量。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ShowNodeHealthSummary(request *model.ShowNodeHealthSummaryRequest) (*model.ShowNodeHealthSummaryResponse, error) {
	requestDef := GenReqDefForShowNodeHealthSummary()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowNodeHealthSummaryResponse), nil
	}
}

// ShowNodeHealthSummaryInvoker 查询节点健康状态统计-ShowNodeHealthSummary
func (c *AicsClient) ShowNodeHealthSummaryInvoker(request *model.ShowNodeHealthSummaryRequest) *ShowNodeHealthSummaryInvoker {
	requestDef := GenReqDefForShowNodeHealthSummary()
	return &ShowNodeHealthSummaryInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CountNodesByTag 按标签条件统计节点数量-CountNodesByTag
//
// 按标签条件统计节点数量接口，用于根据标签、资源名称或资源 ID 等组合条件，统计指定项目下符合条件的节点实例总数。
// 该接口适用于以下场景：仅需获取匹配资源数量、无需分页列表时的快速统计。请求体过滤条件与按标签分页查询节点列表接口相同。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) CountNodesByTag(request *model.CountNodesByTagRequest) (*model.CountNodesByTagResponse, error) {
	requestDef := GenReqDefForCountNodesByTag()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CountNodesByTagResponse), nil
	}
}

// CountNodesByTagInvoker 按标签条件统计节点数量-CountNodesByTag
func (c *AicsClient) CountNodesByTagInvoker(request *model.CountNodesByTagRequest) *CountNodesByTagInvoker {
	requestDef := GenReqDefForCountNodesByTag()
	return &CountNodesByTagInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateNodeTags 创建或覆盖节点标签-CreateNodeTags
//
// 创建或覆盖节点标签接口，用于为指定节点实例批量创建或覆盖用户标签。若标签键已存在则更新其取值，若不存在则新增标签。
// 该接口适用于以下场景：为节点打标签以便分类管理、批量更新已有标签取值等。单次请求中标签键不可重复，单资源用户标签数量上限为 20 个。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) CreateNodeTags(request *model.CreateNodeTagsRequest) (*model.CreateNodeTagsResponse, error) {
	requestDef := GenReqDefForCreateNodeTags()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateNodeTagsResponse), nil
	}
}

// CreateNodeTagsInvoker 创建或覆盖节点标签-CreateNodeTags
func (c *AicsClient) CreateNodeTagsInvoker(request *model.CreateNodeTagsRequest) *CreateNodeTagsInvoker {
	requestDef := GenReqDefForCreateNodeTags()
	return &CreateNodeTagsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteNodeTags 删除节点标签-DeleteNodeTags
//
// 删除节点标签接口，用于为指定节点实例批量删除用户标签，按请求体中的标签键删除对应标签。
// 该接口适用于以下场景：清理不再使用的标签、批量解绑标签等。若待删除的标签不存在，接口仍返回成功（幂等）；删除场景仅校验标签键非空。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) DeleteNodeTags(request *model.DeleteNodeTagsRequest) (*model.DeleteNodeTagsResponse, error) {
	requestDef := GenReqDefForDeleteNodeTags()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteNodeTagsResponse), nil
	}
}

// DeleteNodeTagsInvoker 删除节点标签-DeleteNodeTags
func (c *AicsClient) DeleteNodeTagsInvoker(request *model.DeleteNodeTagsRequest) *DeleteNodeTagsInvoker {
	requestDef := GenReqDefForDeleteNodeTags()
	return &DeleteNodeTagsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListNodeTags 查询节点标签-ListNodeTags
//
// 查询节点标签接口，用于获取指定节点实例上已绑定的全部用户标签。
// 该接口适用于以下场景：查看单个节点的标签详情、标签变更前的核对等。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListNodeTags(request *model.ListNodeTagsRequest) (*model.ListNodeTagsResponse, error) {
	requestDef := GenReqDefForListNodeTags()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListNodeTagsResponse), nil
	}
}

// ListNodeTagsInvoker 查询节点标签-ListNodeTags
func (c *AicsClient) ListNodeTagsInvoker(request *model.ListNodeTagsRequest) *ListNodeTagsInvoker {
	requestDef := GenReqDefForListNodeTags()
	return &ListNodeTagsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListNodesByTag 按标签条件分页查询节点列表-ListNodesByTag
//
// 按标签条件分页查询节点列表接口，用于根据标签、资源名称或资源 ID 等组合条件，分页查询指定项目下符合条件的节点实例列表。
// 该接口适用于以下场景：控制台按标签筛选节点、导出满足条件的资源清单等。请求体过滤条件与统计接口相同，分页通过 query 参数 limit、offset 控制。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListNodesByTag(request *model.ListNodesByTagRequest) (*model.ListNodesByTagResponse, error) {
	requestDef := GenReqDefForListNodesByTag()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListNodesByTagResponse), nil
	}
}

// ListNodesByTagInvoker 按标签条件分页查询节点列表-ListNodesByTag
func (c *AicsClient) ListNodesByTagInvoker(request *model.ListNodesByTagRequest) *ListNodesByTagInvoker {
	requestDef := GenReqDefForListNodesByTag()
	return &ListNodesByTagInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListProjectNodeTags 查询项目下节点已使用的标签-ListProjectNodeTags
//
// 查询项目下节点已使用标签接口，用于获取指定项目中所有节点资源已绑定的标签，并按标签键聚合返回各键下出现过的取值集合。
// 该接口适用于以下场景：控制台标签输入联想、查看项目内标签使用情况、配置标签策略前的标签盘点等。
// 查询完成后，将返回标签键列表及每个键对应的取值去重集合。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListProjectNodeTags(request *model.ListProjectNodeTagsRequest) (*model.ListProjectNodeTagsResponse, error) {
	requestDef := GenReqDefForListProjectNodeTags()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListProjectNodeTagsResponse), nil
	}
}

// ListProjectNodeTagsInvoker 查询项目下节点已使用的标签-ListProjectNodeTags
func (c *AicsClient) ListProjectNodeTagsInvoker(request *model.ListProjectNodeTagsRequest) *ListProjectNodeTagsInvoker {
	requestDef := GenReqDefForListProjectNodeTags()
	return &ListProjectNodeTagsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListNodeTypes 查询节点规格列表-ListNodeTypes
//
// 查询指定项目下当前用户可见的节点规格列表，仅返回公有规格或白名单授权的规格。
// 接口保障最终一致性。该接口为公开接口，需要用户Token鉴权。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListNodeTypes(request *model.ListNodeTypesRequest) (*model.ListNodeTypesResponse, error) {
	requestDef := GenReqDefForListNodeTypes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListNodeTypesResponse), nil
	}
}

// ListNodeTypesInvoker 查询节点规格列表-ListNodeTypes
func (c *AicsClient) ListNodeTypesInvoker(request *model.ListNodeTypesRequest) *ListNodeTypesInvoker {
	requestDef := GenReqDefForListNodeTypes()
	return &ListNodeTypesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowNodeType 查询节点规格详情-ShowNodeType
//
// 查询指定节点规格的详细信息，仅返回当前用户有权限访问的规格。
// 接口保障强一致性。该接口为公开接口，需要用户Token鉴权。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ShowNodeType(request *model.ShowNodeTypeRequest) (*model.ShowNodeTypeResponse, error) {
	requestDef := GenReqDefForShowNodeType()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowNodeTypeResponse), nil
	}
}

// ShowNodeTypeInvoker 查询节点规格详情-ShowNodeType
func (c *AicsClient) ShowNodeTypeInvoker(request *model.ShowNodeTypeRequest) *ShowNodeTypeInvoker {
	requestDef := GenReqDefForShowNodeType()
	return &ShowNodeTypeInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListOperations 查询operation列表-ListOperations
//
// 查询operation列表接口，用于获取指定项目下所有操作记录的列表，支持按批量ID、操作类型、操作状态、资源ID等条件过滤。
// 查询完成后，将返回满足条件的操作记录分页列表，每条记录包含操作类型、状态、时间及关联资源等信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListOperations(request *model.ListOperationsRequest) (*model.ListOperationsResponse, error) {
	requestDef := GenReqDefForListOperations()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListOperationsResponse), nil
	}
}

// ListOperationsInvoker 查询operation列表-ListOperations
func (c *AicsClient) ListOperationsInvoker(request *model.ListOperationsRequest) *ListOperationsInvoker {
	requestDef := GenReqDefForListOperations()
	return &ListOperationsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowOperation 查询operation详情-ShowOperation
//
// 查询operation详情接口，用于获取指定操作记录的详细信息，包括操作类型、状态、创建时间、更新时间及关联的超节点/节点ID等。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ShowOperation(request *model.ShowOperationRequest) (*model.ShowOperationResponse, error) {
	requestDef := GenReqDefForShowOperation()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowOperationResponse), nil
	}
}

// ShowOperationInvoker 查询operation详情-ShowOperation
func (c *AicsClient) ShowOperationInvoker(request *model.ShowOperationRequest) *ShowOperationInvoker {
	requestDef := GenReqDefForShowOperation()
	return &ShowOperationInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// AcceptScheduledEvent 接受并授权执行计划事件操作-AcceptScheduledEvent
//
// 接受并授权执行计划事件接口，用于租户对处于待授权（inquiring）状态的计划事件进行确认授权，授权后事件将进入待执行（scheduled）状态等待系统自动执行。
// 该接口适用于以下场景：租户在控制台确认计划事件、授权系统执行维护或重部署操作等。
// 授权成功后返回200状态码。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) AcceptScheduledEvent(request *model.AcceptScheduledEventRequest) (*model.AcceptScheduledEventResponse, error) {
	requestDef := GenReqDefForAcceptScheduledEvent()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.AcceptScheduledEventResponse), nil
	}
}

// AcceptScheduledEventInvoker 接受并授权执行计划事件操作-AcceptScheduledEvent
func (c *AicsClient) AcceptScheduledEventInvoker(request *model.AcceptScheduledEventRequest) *AcceptScheduledEventInvoker {
	requestDef := GenReqDefForAcceptScheduledEvent()
	return &AcceptScheduledEventInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListScheduledEvents 查询计划事件列表-ListScheduledEvents
//
// 查询计划事件列表接口，用于获取当前项目下租户可见的计划事件，支持按事件类型、状态、集群、超节点、节点等条件过滤，仅返回最近7天内的计划事件。
// 该接口适用于以下场景：控制台查看计划事件进度、按节点或超节点筛选相关事件、事件授权与执行状态跟踪等。
// 查询完成后，将返回计划事件列表及分页信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListScheduledEvents(request *model.ListScheduledEventsRequest) (*model.ListScheduledEventsResponse, error) {
	requestDef := GenReqDefForListScheduledEvents()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListScheduledEventsResponse), nil
	}
}

// ListScheduledEventsInvoker 查询计划事件列表-ListScheduledEvents
func (c *AicsClient) ListScheduledEventsInvoker(request *model.ListScheduledEventsRequest) *ListScheduledEventsInvoker {
	requestDef := GenReqDefForListScheduledEvents()
	return &ListScheduledEventsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListSoftware 列举软件-ListSoftware
//
// 列举软件接口提供用户根据超节点类型族、软件类型和软件状态过滤获取软件信息的能力。适用于以下场景：用户需要升级昇腾软件配套时，可以根据自己的超节点类型族来获取可升级的软件版本信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *AicsClient) ListSoftware(request *model.ListSoftwareRequest) (*model.ListSoftwareResponse, error) {
	requestDef := GenReqDefForListSoftware()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListSoftwareResponse), nil
	}
}

// ListSoftwareInvoker 列举软件-ListSoftware
func (c *AicsClient) ListSoftwareInvoker(request *model.ListSoftwareRequest) *ListSoftwareInvoker {
	requestDef := GenReqDefForListSoftware()
	return &ListSoftwareInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}
