package v3

import (
	httpclient "github.com/huaweicloud/huaweicloud-sdk-go-v3/core"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/core/invoker"
	"github.com/huaweicloud/huaweicloud-sdk-go-v3/services/cloudtable/v3/model"
)

type CloudTableClient struct {
	HcClient *httpclient.HcHttpClient
}

func NewCloudTableClient(hcClient *httpclient.HcHttpClient) *CloudTableClient {
	return &CloudTableClient{HcClient: hcClient}
}

func CloudTableClientBuilder() *httpclient.HcHttpClientBuilder {
	builder := httpclient.NewHcHttpClientBuilder()
	return builder
}

// AddClusterDisk 增加集群磁盘数量
//
// ## 典型场景 ##
// 没有特殊操作场景的要求。
// ## 接口功能 ##
// 为指定集群的指定节点类型增加数据盘数量。
// ## 接口约束 ##
// disk_num 为增加后的磁盘总数，必须大于当前磁盘数，上限为 10。
// 当前仅 StarRocks 集群支持增加磁盘，且只能指定 backend 节点。
// 本接口当前仅支持按需集群。包周期集群、存算分离（计算组）集群的同类操作请通过控制台完成。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) AddClusterDisk(request *model.AddClusterDiskRequest) (*model.AddClusterDiskResponse, error) {
	requestDef := GenReqDefForAddClusterDisk()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.AddClusterDiskResponse), nil
	}
}

// AddClusterDiskInvoker 增加集群磁盘数量
func (c *CloudTableClient) AddClusterDiskInvoker(request *model.AddClusterDiskRequest) *AddClusterDiskInvoker {
	requestDef := GenReqDefForAddClusterDisk()
	return &AddClusterDiskInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CancelBackupRestoreTask 取消恢复任务
//
// ## 典型场景 ##
// 没有特殊操作场景的要求。
// ## 接口功能 ##
// 取消执行中的备份恢复任务。
// ## 接口约束 ##
// 仅执行中（RUNNING）的任务可取消。
// 取消为异步操作，需轮询「查询恢复任务详情」接口确认任务状态变为非 RUNNING；在此之前删除关联备份的请求会被拒绝。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) CancelBackupRestoreTask(request *model.CancelBackupRestoreTaskRequest) (*model.CancelBackupRestoreTaskResponse, error) {
	requestDef := GenReqDefForCancelBackupRestoreTask()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CancelBackupRestoreTaskResponse), nil
	}
}

// CancelBackupRestoreTaskInvoker 取消恢复任务
func (c *CloudTableClient) CancelBackupRestoreTaskInvoker(request *model.CancelBackupRestoreTaskRequest) *CancelBackupRestoreTaskInvoker {
	requestDef := GenReqDefForCancelBackupRestoreTask()
	return &CancelBackupRestoreTaskInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateBackupJob 创建备份任务
//
// ## 典型场景 ##
// 需要为集群配置周期性自动备份，或立即执行一次集群级、库级、表级备份时调用本接口。
// ## 接口功能 ##
// 创建集群的备份任务：type 为 SCHEDULED 时按 start_time、interval_days 周期性备份，并按 retention_count 保留最近若干份；
// type 为 ONE_TIME 时提交后立即执行一次备份。
// database_objects 不传表示集群级备份，只列库表示库级备份，带表清单表示表级备份。
// ## 接口约束 ##
// 备份与恢复能力当前仅 StarRocks 集群支持。
// 集群内不存在任何数据库或表时无法创建备份。
// type 为 SCHEDULED 时 start_time、interval_days、retention_count 必填，且 interval_days 必须大于 0。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) CreateBackupJob(request *model.CreateBackupJobRequest) (*model.CreateBackupJobResponse, error) {
	requestDef := GenReqDefForCreateBackupJob()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateBackupJobResponse), nil
	}
}

// CreateBackupJobInvoker 创建备份任务
func (c *CloudTableClient) CreateBackupJobInvoker(request *model.CreateBackupJobRequest) *CreateBackupJobInvoker {
	requestDef := GenReqDefForCreateBackupJob()
	return &CreateBackupJobInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// CreateCluster 创建集群
//
// ## 典型场景 ##
// 没有特殊操作场景的要求。
//
// ## 接口功能 ##
// 创建一个 CloudTable 集群。创建为异步操作，接口返回集群ID与任务ID。
//
// ## 接口约束 ##
// 本接口创建的是按需计费集群；包周期集群与存算分离（计算组）集群请通过控制台创建。
// 集群名称创建后不可修改，且会作为节点主机名使用，不允许包含下划线。
// 各引擎可选的节点类型、节点数量上下限、磁盘类型与容量范围，请先调用「查询规格列表」接口获取，越界时创建失败。
// 单次请求只创建一个集群，同一账号可创建的集群数量受配额限制。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) CreateCluster(request *model.CreateClusterRequest) (*model.CreateClusterResponse, error) {
	requestDef := GenReqDefForCreateCluster()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.CreateClusterResponse), nil
	}
}

// CreateClusterInvoker 创建集群
func (c *CloudTableClient) CreateClusterInvoker(request *model.CreateClusterRequest) *CreateClusterInvoker {
	requestDef := GenReqDefForCreateCluster()
	return &CreateClusterInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteBackup 删除备份
//
// ## 典型场景 ##
// 没有特殊操作场景的要求。
// ## 接口功能 ##
// 删除指定备份，删除后备份数据不可恢复。
// ## 接口约束 ##
// 备份自身处于备份中状态时不允许删除。
// 备份被进行中的恢复任务引用时不允许删除，请等待恢复任务结束后重试；可先调用「查询恢复任务列表」接口确认该备份没有执行中的恢复任务。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) DeleteBackup(request *model.DeleteBackupRequest) (*model.DeleteBackupResponse, error) {
	requestDef := GenReqDefForDeleteBackup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteBackupResponse), nil
	}
}

// DeleteBackupInvoker 删除备份
func (c *CloudTableClient) DeleteBackupInvoker(request *model.DeleteBackupRequest) *DeleteBackupInvoker {
	requestDef := GenReqDefForDeleteBackup()
	return &DeleteBackupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteBackupJob 删除备份任务
//
// ## 典型场景 ##
// 没有特殊操作场景的要求。
// ## 接口功能 ##
// 删除指定的备份任务。删除后该任务不再产生新的备份；已产生的备份可随请求一并删除。
// ## 接口约束 ##
// is_delete_backups 为 true 时同时删除该任务已产生的备份，备份删除后不可恢复；为 false 时仅删除任务配置，保留已有备份。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) DeleteBackupJob(request *model.DeleteBackupJobRequest) (*model.DeleteBackupJobResponse, error) {
	requestDef := GenReqDefForDeleteBackupJob()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteBackupJobResponse), nil
	}
}

// DeleteBackupJobInvoker 删除备份任务
func (c *CloudTableClient) DeleteBackupJobInvoker(request *model.DeleteBackupJobRequest) *DeleteBackupJobInvoker {
	requestDef := GenReqDefForDeleteBackupJob()
	return &DeleteBackupJobInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// DeleteCluster 删除集群
//
// ## 典型场景 ##
// 没有特殊操作场景的要求。
// ## 接口功能 ##
// 删除指定集群并释放其节点与存储资源，删除后集群内数据不可恢复。
// ## 接口约束 ##
// 存在进行中的变更或备份、恢复任务时请求会被拒绝，需等待任务结束后重试。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) DeleteCluster(request *model.DeleteClusterRequest) (*model.DeleteClusterResponse, error) {
	requestDef := GenReqDefForDeleteCluster()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.DeleteClusterResponse), nil
	}
}

// DeleteClusterInvoker 删除集群
func (c *CloudTableClient) DeleteClusterInvoker(request *model.DeleteClusterRequest) *DeleteClusterInvoker {
	requestDef := GenReqDefForDeleteCluster()
	return &DeleteClusterInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExpandClusterDisk 扩容集群磁盘容量
//
// ## 典型场景 ##
// 没有特殊操作场景的要求。
// ## 接口功能 ##
// 对指定集群的指定节点类型扩容单盘容量。
// ## 接口约束 ##
// 扩容后的单盘容量必须大于当前容量，且必须为 100 的整数倍（支持增加磁盘的集群为 10 的整数倍）。
// 上限按节点类型区分：frontend 不超过 2000 GB，zookeeper 不超过 1000 GB，regionserver 不超过 30000 GB，
// backend 与 server 不超过账号配额上限。
// HBase 集群仅 regionserver 支持磁盘容量扩容。
// 本接口当前仅支持按需集群。包周期集群、存算分离（计算组）集群的同类操作请通过控制台完成。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) ExpandClusterDisk(request *model.ExpandClusterDiskRequest) (*model.ExpandClusterDiskResponse, error) {
	requestDef := GenReqDefForExpandClusterDisk()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExpandClusterDiskResponse), nil
	}
}

// ExpandClusterDiskInvoker 扩容集群磁盘容量
func (c *CloudTableClient) ExpandClusterDiskInvoker(request *model.ExpandClusterDiskRequest) *ExpandClusterDiskInvoker {
	requestDef := GenReqDefForExpandClusterDisk()
	return &ExpandClusterDiskInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ExpandClusterNodes 扩容集群节点
//
// ## 典型场景 ##
// 没有特殊操作场景的要求。
// ## 接口功能 ##
// 对指定集群的指定节点类型进行水平扩容，增加该类型的节点数量。
// ## 接口约束 ##
// 扩容后的节点总数必须大于当前节点数，上限由引擎与账号配额决定，可通过「查询规格列表」接口获取取值范围。
// Doris 与 StarRocks 的 FE 节点数必须为奇数。
// ClickHouse 的 server 节点数：dual 部署模式与多可用区集群要求为偶数，singleReplica 部署模式无奇偶限制；
// - node_num 语义为扩容后的节点总数，非新增数量。
// ClickHouse 的 zookeeper 节点数量固定为 3；
// - keeper 特性当前仅部分局点开放，未开放局点传 ck_keeper_type&#x3D;keeper 会返回参数错误。
// 本接口当前仅支持按需集群。包周期集群、存算分离（计算组）集群的同类操作请通过控制台完成。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) ExpandClusterNodes(request *model.ExpandClusterNodesRequest) (*model.ExpandClusterNodesResponse, error) {
	requestDef := GenReqDefForExpandClusterNodes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ExpandClusterNodesResponse), nil
	}
}

// ExpandClusterNodesInvoker 扩容集群节点
func (c *CloudTableClient) ExpandClusterNodesInvoker(request *model.ExpandClusterNodesRequest) *ExpandClusterNodesInvoker {
	requestDef := GenReqDefForExpandClusterNodes()
	return &ExpandClusterNodesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListBackupJobs 查询备份任务列表
//
// ## 典型场景 ##
// 没有特殊操作场景的要求。
// ## 接口功能 ##
// 查询指定集群的备份任务列表，支持按任务类型、关键字与排序字段过滤并分页返回。
// ## 接口约束 ##
// 备份与恢复能力当前仅 StarRocks 集群支持。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) ListBackupJobs(request *model.ListBackupJobsRequest) (*model.ListBackupJobsResponse, error) {
	requestDef := GenReqDefForListBackupJobs()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListBackupJobsResponse), nil
	}
}

// ListBackupJobsInvoker 查询备份任务列表
func (c *CloudTableClient) ListBackupJobsInvoker(request *model.ListBackupJobsRequest) *ListBackupJobsInvoker {
	requestDef := GenReqDefForListBackupJobs()
	return &ListBackupJobsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListBackupRestoreTasks 查询恢复任务列表
//
// ## 典型场景 ##
// 没有特殊操作场景的要求。
// ## 接口功能 ##
// 查询指定集群的备份与恢复任务列表，支持按任务类型（BACKUP 备份、RESTORE 恢复）与任务 ID 过滤，并可按开始时间或结束时间排序分页返回。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) ListBackupRestoreTasks(request *model.ListBackupRestoreTasksRequest) (*model.ListBackupRestoreTasksResponse, error) {
	requestDef := GenReqDefForListBackupRestoreTasks()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListBackupRestoreTasksResponse), nil
	}
}

// ListBackupRestoreTasksInvoker 查询恢复任务列表
func (c *CloudTableClient) ListBackupRestoreTasksInvoker(request *model.ListBackupRestoreTasksRequest) *ListBackupRestoreTasksInvoker {
	requestDef := GenReqDefForListBackupRestoreTasks()
	return &ListBackupRestoreTasksInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListBackups 查询备份列表
//
// ## 典型场景 ##
// 需要浏览集群已有备份、选择某个备份用于恢复时调用本接口。
// ## 接口功能 ##
// 查询指定集群的备份列表，支持按备份来源、关键字与排序字段过滤并分页返回。
// ## 接口约束 ##
// 备份与恢复能力当前仅 StarRocks 集群支持。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) ListBackups(request *model.ListBackupsRequest) (*model.ListBackupsResponse, error) {
	requestDef := GenReqDefForListBackups()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListBackupsResponse), nil
	}
}

// ListBackupsInvoker 查询备份列表
func (c *CloudTableClient) ListBackupsInvoker(request *model.ListBackupsRequest) *ListBackupsInvoker {
	requestDef := GenReqDefForListBackups()
	return &ListBackupsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListClickHouseShards 查询分片信息
//
// ## 典型场景 ##
// ClickHouse 集群进行缩容前，需要先获取分片与节点的对应关系时调用本接口。
// ## 接口功能 ##
// 查询 ClickHouse 集群的分片信息，返回各逻辑集群（v_cluster_name）下的分片与节点对应关系，缩容时用于选取待下线节点 ID。
// ## 接口约束 ##
// 本接口仅适用于 ClickHouse 集群，其他引擎的集群不涉及分片信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) ListClickHouseShards(request *model.ListClickHouseShardsRequest) (*model.ListClickHouseShardsResponse, error) {
	requestDef := GenReqDefForListClickHouseShards()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListClickHouseShardsResponse), nil
	}
}

// ListClickHouseShardsInvoker 查询分片信息
func (c *CloudTableClient) ListClickHouseShardsInvoker(request *model.ListClickHouseShardsRequest) *ListClickHouseShardsInvoker {
	requestDef := GenReqDefForListClickHouseShards()
	return &ListClickHouseShardsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListClusterInstances 查询集群实例列表
//
// ## 典型场景 ##
// 重启单个节点前确认节点名称，或对非 ClickHouse 集群缩容前选择待下线的节点时调用本接口；ClickHouse 集群缩容请改用「查询分片信息」接口取节点 ID。
// ## 接口功能 ##
// 查询指定集群的节点列表，返回节点名称、IP、节点 ID、节点类型、是否主节点等信息。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) ListClusterInstances(request *model.ListClusterInstancesRequest) (*model.ListClusterInstancesResponse, error) {
	requestDef := GenReqDefForListClusterInstances()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListClusterInstancesResponse), nil
	}
}

// ListClusterInstancesInvoker 查询集群实例列表
func (c *CloudTableClient) ListClusterInstancesInvoker(request *model.ListClusterInstancesRequest) *ListClusterInstancesInvoker {
	requestDef := GenReqDefForListClusterInstances()
	return &ListClusterInstancesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListClusters 查询集群列表
//
// ## 典型场景 ##
// 没有特殊操作场景的要求。
// ## 接口功能 ##
// 查询当前项目下的集群列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) ListClusters(request *model.ListClustersRequest) (*model.ListClustersResponse, error) {
	requestDef := GenReqDefForListClusters()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListClustersResponse), nil
	}
}

// ListClustersInvoker 查询集群列表
func (c *CloudTableClient) ListClustersInvoker(request *model.ListClustersRequest) *ListClustersInvoker {
	requestDef := GenReqDefForListClusters()
	return &ListClustersInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ListFlavors 查询规格列表
//
// ## 典型场景 ##
// 创建集群、变更规格或扩容节点前，需要获取指定引擎可用规格清单时调用本接口。
// ## 接口功能 ##
// 查询规格列表：不传 datastore_type 时返回全部引擎的规格，不传 datastore_version 时返回该引擎全部版本的规格；
// 返回内容包含各规格的 CPU、内存、节点类型、磁盘容量范围，以及各磁盘类型与规格在各可用区的售卖状态（normal 表示可购买，sellout 表示该可用区已售罄）。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) ListFlavors(request *model.ListFlavorsRequest) (*model.ListFlavorsResponse, error) {
	requestDef := GenReqDefForListFlavors()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ListFlavorsResponse), nil
	}
}

// ListFlavorsInvoker 查询规格列表
func (c *CloudTableClient) ListFlavorsInvoker(request *model.ListFlavorsRequest) *ListFlavorsInvoker {
	requestDef := GenReqDefForListFlavors()
	return &ListFlavorsInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RestartCluster 重启集群
//
// ## 典型场景 ##
// 集群整体不可用需要整体重启恢复，或需要在业务可读写的前提下按节点类型逐个滚动重启时调用本接口。
// ## 接口功能 ##
// 重启指定集群的节点。不传请求体或传空对象时全量重启全部节点；
// restart_mode 为 rolling_restart 时按 instance_type 指定的节点类型逐个重启，其余节点继续提供读写。
// ## 接口约束 ##
// 集群须处于运行中（ACTIVE）状态；存在进行中的变更或备份、恢复任务时请求会被拒绝。
// restart_mode 为 rolling_restart 时 instance_type 必填，取值须与集群引擎匹配。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) RestartCluster(request *model.RestartClusterRequest) (*model.RestartClusterResponse, error) {
	requestDef := GenReqDefForRestartCluster()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RestartClusterResponse), nil
	}
}

// RestartClusterInvoker 重启集群
func (c *CloudTableClient) RestartClusterInvoker(request *model.RestartClusterRequest) *RestartClusterInvoker {
	requestDef := GenReqDefForRestartCluster()
	return &RestartClusterInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RestartInstance 重启节点
//
// ## 典型场景 ##
// 没有特殊操作场景的要求。
// ## 接口功能 ##
// 重启指定集群的指定节点，用于节点异常恢复。
// ## 接口约束 ##
// 一次调用只重启一个节点，instance_name 须取自「查询集群实例列表」接口返回的节点名称。
// 集群须处于运行中（ACTIVE）状态；存在进行中的变更任务时请求会被拒绝。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) RestartInstance(request *model.RestartInstanceRequest) (*model.RestartInstanceResponse, error) {
	requestDef := GenReqDefForRestartInstance()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RestartInstanceResponse), nil
	}
}

// RestartInstanceInvoker 重启节点
func (c *CloudTableClient) RestartInstanceInvoker(request *model.RestartInstanceRequest) *RestartInstanceInvoker {
	requestDef := GenReqDefForRestartInstance()
	return &RestartInstanceInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// RestoreBackup 恢复备份
//
// ## 典型场景 ##
// 数据误删需要回滚、需要将历史备份恢复到当前集群，或需要把备份恢复到另一个集群时调用本接口。
// ## 接口功能 ##
// 将指定备份恢复到路径指定的集群：不传 database_mappings 时按备份内的库表全量恢复；传入时按指定库表与目标库名、目标表名恢复部分对象。
// 提交成功返回恢复任务 ID（task_id），恢复为异步执行，需调用「查询恢复任务详情」接口轮询至任务结束。
// ## 接口约束 ##
// 备份与恢复能力当前仅 StarRocks 集群支持。
// 目标集群须处于运行中（ACTIVE）状态，且引擎与版本须与备份一致，否则请求会被拒绝。
// 备份须处于可用状态，正在备份的备份不可用于恢复。
// 同一集群同时只允许一个恢复任务执行，存在运行中的恢复任务时发起新的恢复会被拒绝。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) RestoreBackup(request *model.RestoreBackupRequest) (*model.RestoreBackupResponse, error) {
	requestDef := GenReqDefForRestoreBackup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.RestoreBackupResponse), nil
	}
}

// RestoreBackupInvoker 恢复备份
func (c *CloudTableClient) RestoreBackupInvoker(request *model.RestoreBackupRequest) *RestoreBackupInvoker {
	requestDef := GenReqDefForRestoreBackup()
	return &RestoreBackupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowBackup 查询备份详情
//
// ## 典型场景 ##
// 恢复前需要核对备份的引擎版本与对象范围时调用本接口。
// ## 接口功能 ##
// 查询指定备份的详情，包含备份信息与备份包含的数据库对象列表。
// ## 接口约束 ##
// 备份与恢复能力当前仅 StarRocks 集群支持。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) ShowBackup(request *model.ShowBackupRequest) (*model.ShowBackupResponse, error) {
	requestDef := GenReqDefForShowBackup()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowBackupResponse), nil
	}
}

// ShowBackupInvoker 查询备份详情
func (c *CloudTableClient) ShowBackupInvoker(request *model.ShowBackupRequest) *ShowBackupInvoker {
	requestDef := GenReqDefForShowBackup()
	return &ShowBackupInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowBackupJob 查询备份任务详情
//
// ## 典型场景 ##
// 没有特殊操作场景的要求。
// ## 接口功能 ##
// 查询指定备份任务的详情，包含任务配置与备份的数据库对象列表。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) ShowBackupJob(request *model.ShowBackupJobRequest) (*model.ShowBackupJobResponse, error) {
	requestDef := GenReqDefForShowBackupJob()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowBackupJobResponse), nil
	}
}

// ShowBackupJobInvoker 查询备份任务详情
func (c *CloudTableClient) ShowBackupJobInvoker(request *model.ShowBackupJobRequest) *ShowBackupJobInvoker {
	requestDef := GenReqDefForShowBackupJob()
	return &ShowBackupJobInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowBackupRestoreTask 查询恢复任务详情
//
// ## 典型场景 ##
// 没有特殊操作场景的要求。
// ## 接口功能 ##
// 查询指定备份恢复任务的详情，包含任务状态、恢复进度与库表映射。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) ShowBackupRestoreTask(request *model.ShowBackupRestoreTaskRequest) (*model.ShowBackupRestoreTaskResponse, error) {
	requestDef := GenReqDefForShowBackupRestoreTask()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowBackupRestoreTaskResponse), nil
	}
}

// ShowBackupRestoreTaskInvoker 查询恢复任务详情
func (c *CloudTableClient) ShowBackupRestoreTaskInvoker(request *model.ShowBackupRestoreTaskRequest) *ShowBackupRestoreTaskInvoker {
	requestDef := GenReqDefForShowBackupRestoreTask()
	return &ShowBackupRestoreTaskInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowClusterDetail 查询集群详情
//
// ## 典型场景 ##
// 没有特殊操作场景的要求。
// ## 接口功能 ##
// 查询指定集群的详情，返回集群基础信息、网络配置、节点实例、操作结果以及创建时间与更新时间。
// ## 接口约束 ##
// 集群处于创建中（BUILD）时节点实例尚未就绪，此时查询会被拒绝；请在集群进入运行中（ACTIVE）后查询。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) ShowClusterDetail(request *model.ShowClusterDetailRequest) (*model.ShowClusterDetailResponse, error) {
	requestDef := GenReqDefForShowClusterDetail()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowClusterDetailResponse), nil
	}
}

// ShowClusterDetailInvoker 查询集群详情
func (c *CloudTableClient) ShowClusterDetailInvoker(request *model.ShowClusterDetailRequest) *ShowClusterDetailInvoker {
	requestDef := GenReqDefForShowClusterDetail()
	return &ShowClusterDetailInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShowClusterJob 查询任务状态
//
// ## 典型场景 ##
// 调用创建集群、扩容集群节点、缩容集群、变更集群规格、扩容集群磁盘、增加集群磁盘、重启集群、重启实例等异步接口后，需要确认任务是否已结束。
// ## 接口功能 ##
// 查询指定异步任务的执行状态。
// ## 接口约束 ##
// 只读接口，可反复轮询，建议轮询间隔不小于 5 秒。历史任务记录会被周期性清理，超过保留期后查询不到该任务记录。
// 本接口只接受集群类异步任务返回的 job_id，备份任务与恢复任务的标识不属于本接口的查询范围。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) ShowClusterJob(request *model.ShowClusterJobRequest) (*model.ShowClusterJobResponse, error) {
	requestDef := GenReqDefForShowClusterJob()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShowClusterJobResponse), nil
	}
}

// ShowClusterJobInvoker 查询任务状态
func (c *CloudTableClient) ShowClusterJobInvoker(request *model.ShowClusterJobRequest) *ShowClusterJobInvoker {
	requestDef := GenReqDefForShowClusterJob()
	return &ShowClusterJobInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// ShrinkClusterNodes 缩容集群
//
// ## 典型场景 ##
// 没有特殊操作场景的要求。
// ## 接口功能 ##
// 按指定的待下线节点列表对集群缩容，下线节点所在节点类型的数量随之减少。
// ## 接口约束 ##
// 须在 node_list 中列出待下线节点的 ID（每次 1-50 个，节点须处于可用状态，ID 取自「查询集群实例列表」接口返回的 instance_id）。
// ClickHouse 集群缩容还须指定 v_cluster_name 与 target_node_list，两者取值均来自「查询分片信息」接口。
// 缩容后各组件节点数不得低于副本下限：HBase 的 RegionServer 不得少于 2 个；Doris、StarRocks 的 FE 与 BE 均不得少于 3 个；
// ClickHouse 双副本（dual）集群要求缩容前节点数不少于 4 个、单次固定缩减 2 个节点，单副本（singleReplica）集群要求缩容前节点数不少于 3 个、
// 单次固定缩减 1 个节点，两者缩容后均至少保留 2 个节点。
// ClickHouse 集群缩容还必须指定 target_node_list，双副本（dual）集群目标节点数必须为偶数；未指定或为空时请求会被拒绝。
// 本接口当前仅支持按需集群。包周期集群、存算分离（计算组）集群的同类操作请通过控制台完成。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) ShrinkClusterNodes(request *model.ShrinkClusterNodesRequest) (*model.ShrinkClusterNodesResponse, error) {
	requestDef := GenReqDefForShrinkClusterNodes()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.ShrinkClusterNodesResponse), nil
	}
}

// ShrinkClusterNodesInvoker 缩容集群
func (c *CloudTableClient) ShrinkClusterNodesInvoker(request *model.ShrinkClusterNodesRequest) *ShrinkClusterNodesInvoker {
	requestDef := GenReqDefForShrinkClusterNodes()
	return &ShrinkClusterNodesInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateBackupJob 更新备份任务
//
// ## 典型场景 ##
// 需要调整已有备份任务的执行周期、保留份数、启用状态或备份对象范围时调用本接口。
// ## 接口功能 ##
// 更新指定备份任务的配置，包含任务名称、备份对象范围、执行周期、保留份数、启用状态与描述；任务类型创建后不可变更。
// ## 接口约束 ##
// 请求体必须包含 job_name，其余字段未传入时保持原有值；
// 定时任务的 start_time、interval_days、retention_count 未传时同样沿用现有任务。修改前建议先调用「查询备份任务详情」接口获取当前配置。
// 仅 SCHEDULED 任务支持更新。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) UpdateBackupJob(request *model.UpdateBackupJobRequest) (*model.UpdateBackupJobResponse, error) {
	requestDef := GenReqDefForUpdateBackupJob()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateBackupJobResponse), nil
	}
}

// UpdateBackupJobInvoker 更新备份任务
func (c *CloudTableClient) UpdateBackupJobInvoker(request *model.UpdateBackupJobRequest) *UpdateBackupJobInvoker {
	requestDef := GenReqDefForUpdateBackupJob()
	return &UpdateBackupJobInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateClusterFlavor 变更集群规格
//
// ## 典型场景 ##
// 没有特殊操作场景的要求。
// ## 接口功能 ##
// 变更指定集群中某一节点类型的规格，并按 requestBody 中的 restart_mode 重启相关节点。
// ## 接口约束 ##
// 一次调用只能变更一种节点类型，由 path 参数 instance_type 指定。
// 目标规格须在「查询规格列表」接口返回的可选规格内，否则请求会被拒绝。
// restart_mode 为 rolling_restart 时按节点逐个重启，仅 doris、hbase、starrocks 支持。
// 本接口当前仅支持按需集群。包周期集群、存算分离（计算组）集群的同类操作请通过控制台完成。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) UpdateClusterFlavor(request *model.UpdateClusterFlavorRequest) (*model.UpdateClusterFlavorResponse, error) {
	requestDef := GenReqDefForUpdateClusterFlavor()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateClusterFlavorResponse), nil
	}
}

// UpdateClusterFlavorInvoker 变更集群规格
func (c *CloudTableClient) UpdateClusterFlavorInvoker(request *model.UpdateClusterFlavorRequest) *UpdateClusterFlavorInvoker {
	requestDef := GenReqDefForUpdateClusterFlavor()
	return &UpdateClusterFlavorInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}

// UpdateClusterInfo 修改集群信息
//
// ## 典型场景 ##
// 没有特殊操作场景的要求。
// ## 接口功能 ##
// 修改指定集群的别名，或替换集群绑定的安全组。
// ## 接口约束 ##
// cluster_alias 与 sg_id_list 必须且只能传入其中一项，同时传入或都不传入时请求会被拒绝。
// 仅运行中（ACTIVE）状态的集群可修改。
//
// Please refer to HUAWEI cloud API Explorer for details.
func (c *CloudTableClient) UpdateClusterInfo(request *model.UpdateClusterInfoRequest) (*model.UpdateClusterInfoResponse, error) {
	requestDef := GenReqDefForUpdateClusterInfo()

	if resp, err := c.HcClient.Sync(request, requestDef); err != nil {
		return nil, err
	} else {
		return resp.(*model.UpdateClusterInfoResponse), nil
	}
}

// UpdateClusterInfoInvoker 修改集群信息
func (c *CloudTableClient) UpdateClusterInfoInvoker(request *model.UpdateClusterInfoRequest) *UpdateClusterInfoInvoker {
	requestDef := GenReqDefForUpdateClusterInfo()
	return &UpdateClusterInfoInvoker{invoker.NewBaseInvoker(c.HcClient, request, requestDef)}
}
