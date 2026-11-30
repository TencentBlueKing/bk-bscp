export interface IPieDatum {
  name: string;
  value: number;
  color?: string;
}

export interface IOverviewCard {
  title: string;
  value: number;
  sub: string;
  tone?: 'warn' | 'muted' | '';
}

export type TaskStatus = 'FAILURE';

export interface IDetailRow {
  taskId: string;
  creator: string;
  processInstanceId: number;
  status: TaskStatus;
  startTime: string;
  endTime: string;
  errorCode: number | null;
  failedReason: string;
}

export interface IGlobalFilter {
  timeRange: [string, string];
  orgIds: string[];
  creators: string[];
}

/** 统计数据中的分布项（饼图） */
export interface IDistributionItem {
  key: string;
  name: string;
  value: number;
}

/** /config/task_batch/statistics 请求参数 */
export interface ITaskBatchStatisticsQuery {
  time_range_start?: string;
  time_range_end?: string;
  creators?: string[];
}

/** 概览统计 */
export interface ITaskBatchOverview {
  platform_bug_failed: number;
  failed: number;
  total: number;
  ignored: number;
  success: number;
  not_started: number;
  running: number;
  failure_rate: number;
}

/**
 * /config/task_batch/statistics 返回的 body.data
 * 概览卡片与三张饼图共用这一份数据。
 * creators / businesses 的完整字段名待接口文档下半部分确认。
 */
export interface ITaskBatchStatistics {
  overview: ITaskBatchOverview;
  error_codes: IDistributionItem[];
  creators?: IDistributionItem[];
  businesses?: IDistributionItem[];
}

/** 失败明细扩展筛选条件（与 TaskFailureSearch 对齐，时间字段为单选单值） */
export interface IFailureTaskSearch {
  task_ids?: string[];
  creators?: string[];
  statuses?: string[];
  biz_names?: string[];
  biz_ids?: string[];
  start_time?: string;
  end_time?: string;
  error_codes?: string[];
  failure_message?: string;
}

/** /config/task_batch/statistics/failure_tasks 请求参数 */
export interface IFailureTasksQuery {
  time_range_start?: string;
  time_range_end?: string;
  creators?: string[];
  start: number;
  limit: number;
  search?: IFailureTaskSearch;
}

/** failure_tasks 返回的单条明细（接口原始字段） */
export interface IFailureTaskItem {
  task_id: string;
  creator: string;
  cc_process_id: number;
  status: TaskStatus;
  start: string;
  end: string;
  error_code: number;
  failed_reason: string;
  biz_id: string;
  biz_name: string;
  batch_id: number;
}

/** filter_options 中的单个选项 */
export interface IFilterOption {
  id: string;
  name: string;
}

/** failure_tasks 返回的 filter_options（键名为接口原始字段，时间字段为复数） */
export interface IFailureTasksFilterOptions {
  task_ids?: IFilterOption[];
  creators?: IFilterOption[];
  statuses?: IFilterOption[];
  biz_names?: IFilterOption[];
  biz_ids?: IFilterOption[];
  start_times?: IFilterOption[];
  end_times?: IFilterOption[];
  error_codes?: IFilterOption[];
}

/** /config/task_batch/statistics/failure_tasks 返回的 body.data */
export interface IFailureTasksResult {
  count: number;
  list: IFailureTaskItem[];
  filter_options?: IFailureTasksFilterOptions;
}

