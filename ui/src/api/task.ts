import http from '../request';
import type {
  IFailureTasksQuery,
  IFailureTasksResult,
  ITaskBatchStatistics,
  ITaskBatchStatisticsQuery,
} from '../types/process-operation-statistics';

/**
 * 获取任务历史列表
 * @param bizId 业务ID
 * @param params 查询参数
 * @returns
 */
export const getTaskHistoryList = (biz_id: string, query: any) =>
  http.post(`/config/biz_id/${biz_id}/task_batch/list`, query).then((res) => res.data);

/**
 * 获取任务详情列表
 * @param bizId 业务ID
 * @param taskId 任务id
 * @param param 查询参数
 */
export const getTaskDetailList = (biz_id: string, taskId: number, query: any) =>
  http.post(`/config/biz_id/${biz_id}/task_batch/${taskId}/detail`, query).then((res) => res.data);

/**
 * 重试失败任务
 * @param bizId 业务ID
 * @param taskId 任务id
 * @param task_action 任务动作
 */
export const retryTask = (biz_id: string, taskId: number, task_action: string) =>
  http.post(`/config/biz_id/${biz_id}/task_batch/${taskId}/retry`, { task_action }).then((res) => res.data);

/**
 * 任务对比查看
 * @param bizId 业务ID
 * @param taskId 任务id
 */
export const taskCompare = (biz_id: string, taskId: string) =>
  http.get(`/config/biz_id/${biz_id}/config_instances/diff/${taskId}`).then((res) => res.data);

/**
 * 获取进程操作统计数据（概览卡片与三张饼图同源）
 * @param query 查询参数（时间范围、执行者）
 * @param signal 可选，用于取消在途请求
 */
export const getTaskBatchStatistics = (query: ITaskBatchStatisticsQuery, signal?: AbortSignal) =>
  http.post('/config/task_batch/statistics', query, { signal }).then((res) => res.data as ITaskBatchStatistics);

/**
 * 获取进程操作失败任务明细（与概览同口径，服务端分页）
 * @param query 查询参数（时间范围、执行者、分页）
 * @param signal 可选，用于取消在途请求
 */
export const getFailureTasks = (query: IFailureTasksQuery, signal?: AbortSignal) =>
  http
    .post('/config/task_batch/statistics/failure_tasks', query, { signal })
    .then((res) => res.data as IFailureTasksResult);
