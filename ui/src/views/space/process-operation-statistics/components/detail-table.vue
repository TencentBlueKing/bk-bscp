<template>
  <section class="panel detail">
    <div class="panel-head">
      <h2>{{ t('明细') }}</h2>
      <span class="panel-sub">{{ t('失败实例列表与概览同口径') }}</span>
    </div>
    <SearchSelector
      class="detail-search"
      :search-field="searchField"
      :placeholder="t('任务ID/创建人/执行状态/业务名称/业务ID/开始时间/结束时间/错误码/失败信息')"
      @search="handleSearch" />
    <bk-table :data="rows" :max-height="420">
      <bk-table-column :label="t('任务ID')" prop="taskId" width="220" show-overflow-tooltip />
      <bk-table-column :label="t('创建人（操作人）')" prop="creator" width="110" />
      <bk-table-column :label="t('进程实例ID')" prop="processInstanceId" width="130" />
      <bk-table-column :label="t('执行状态')" width="100">
        <template #default="{ row }">
          <bk-tag :theme="statusThemeMap[row.status as TaskStatus]">
            {{ statusMap[row.status as TaskStatus] }}
          </bk-tag>
        </template>
      </bk-table-column>
      <bk-table-column :label="t('开始时间')" prop="startTime" width="180" />
      <bk-table-column :label="t('结束时间')" prop="endTime" width="180" />
      <bk-table-column :label="t('错误码')" width="110">
        <template #default="{ row }">{{ row.errorCode ?? '--' }}</template>
      </bk-table-column>
      <bk-table-column :label="t('失败原因')" min-width="240">
        <template #default="{ row }">
          <span class="reason" v-bk-tooltips="{ content: row.failedReason, placement: 'top' }">
            {{ row.failedReason }}
          </span>
        </template>
      </bk-table-column>
      <template #empty>
        <div class="empty">{{ t('暂无数据') }}</div>
      </template>
    </bk-table>

    <bk-pagination
      v-show="total > 0"
      class="pager"
      :model-value="currentPage"
      :count="total"
      :limit="pageSize"
      :limit-list="[10, 20, 50]"
      location="right"
      :layout="['total', 'limit', 'list']"
      @change="handlePageChange"
      @limit-change="handleLimitChange" />
  </section>
</template>

<script setup lang="ts">
  import { computed, ref, watch } from 'vue';
  import { useI18n } from 'vue-i18n';
  import { getFailureTasks } from '../../../../api/task';
  import SearchSelector from '../../../../components/search-selector.vue';
  import {
    STATUS_MAP,
    STATUS_THEME_MAP,
  } from '../../../../constants/process-operation-statistics';
  import type {
    IDetailRow,
    IFailureTaskItem,
    IFailureTasksFilterOptions,
    IFailureTaskSearch,
    IFailureTasksQuery,
    TaskStatus,
  } from '../../../../types/process-operation-statistics';

  const props = defineProps<{ timeRange: string[]; creators?: string[] }>();
  const { t } = useI18n();

  const currentPage = ref(1);
  const pageSize = ref(10);
  const total = ref(0);
  const rows = ref<IDetailRow[]>([]);
  const search = ref<IFailureTaskSearch>({});
  const filterOptions = ref<IFailureTasksFilterOptions>({});
  let requestId = 0;

  const statusMap = STATUS_MAP;
  const statusThemeMap = STATUS_THEME_MAP;

  // 时间字段请求用单数、响应用复数，且为单选；其余字段同名；失败信息为自由输入、不提供选项
  const searchField = computed(() => [
    { field: 'task_ids', label: t('任务ID'), children: filterOptions.value.task_ids ?? [] },
    { field: 'creators', label: t('创建人（操作人）'), children: filterOptions.value.creators ?? [] },
    { field: 'statuses', label: t('执行状态'), children: filterOptions.value.statuses ?? [] },
    { field: 'biz_names', label: t('业务名称'), children: filterOptions.value.biz_names ?? [] },
    { field: 'biz_ids', label: t('业务ID'), children: filterOptions.value.biz_ids ?? [] },
    {
      field: 'start_time',
      label: t('开始时间'),
      children: filterOptions.value.start_times ?? [],
      multiple: false,
    },
    {
      field: 'end_time',
      label: t('结束时间'),
      children: filterOptions.value.end_times ?? [],
      multiple: false,
    },
    { field: 'error_codes', label: t('错误码'), children: filterOptions.value.error_codes ?? [] },
    { field: 'failure_message', label: t('失败信息'), children: [] },
  ]);

  const arraySearchFields: (keyof IFailureTaskSearch)[] = [
    'task_ids',
    'creators',
    'statuses',
    'biz_names',
    'biz_ids',
    'error_codes',
  ];
  const singleSearchFields: (keyof IFailureTaskSearch)[] = ['start_time', 'end_time', 'failure_message'];

  // 多选字段输出数组、单选与自由输入字段输出字符串；无选中项时不写入该字段，避免误过滤
  const handleSearch = (value: Record<string, string | string[]>) => {
    const next: IFailureTaskSearch = {};
    arraySearchFields.forEach((field) => {
      const raw = value[field];
      let list: string[] = [];
      if (Array.isArray(raw)) {
        list = raw;
      } else if (raw) {
        list = [raw];
      }
      if (list.length) (next[field] as string[]) = list;
    });
    singleSearchFields.forEach((field) => {
      const raw = value[field];
      const first = Array.isArray(raw) ? raw[0] : raw;
      if (first) (next[field] as string) = first;
    });
    search.value = next;
    currentPage.value = 1;
    fetchRows();
  };

  // error_code 为 0 时无具体错误码，映射为 null 用于表格展示
  const toDetailRow = (item: IFailureTaskItem): IDetailRow => ({
    taskId: item.task_id,
    creator: item.creator,
    processInstanceId: item.cc_process_id,
    status: item.status,
    startTime: item.start,
    endTime: item.end,
    errorCode: item.error_code || null,
    failedReason: item.failed_reason,
  });

  const fetchRows = async () => {
    requestId += 1;
    const currentId = requestId;
    try {
      const query: IFailureTasksQuery = {
        time_range_start: props.timeRange[0],
        time_range_end: props.timeRange[1],
        creators: props.creators ?? [],
        start: (currentPage.value - 1) * pageSize.value,
        limit: pageSize.value,
      };
      if (Object.keys(search.value).length) query.search = search.value;
      const res = await getFailureTasks(query);
      if (currentId !== requestId) return;
      filterOptions.value = res?.filter_options ?? {};
      total.value = res?.count ?? 0;
      rows.value = (res?.list ?? []).map(toDetailRow);
    } catch {
      // 错误提示由请求拦截器统一处理，此处保留上一次的数据
    }
  };

  const handlePageChange = (page: number) => {
    currentPage.value = page;
    fetchRows();
  };

  const handleLimitChange = (limit: number) => {
    pageSize.value = limit;
    currentPage.value = 1;
    fetchRows();
  };

  // 初始请求由 GlobalFilter 挂载后抛出的 change 触发（此时时间已是 RFC3339），避免用相对表达式发无效请求
  // 全局时间范围或执行者变化时回到第一页重新拉取，保证与概览同口径
  watch(
    () => [props.timeRange, props.creators],
    () => {
      currentPage.value = 1;
      fetchRows();
    },
  );

</script>

<style scoped lang="scss">
  .panel {
    background: #fff;
    border: 1px solid #e6eaf2;
    border-radius: 6px;
    padding: 18px 22px 20px;
    margin-bottom: 16px;
  }
  .panel-head {
    display: flex;
    align-items: baseline;
    gap: 12px;
    margin-bottom: 16px;
    h2 {
      position: relative;
      margin: 0;
      padding-left: 10px;
      font-size: 15px;
      font-weight: 600;
      color: #313238;
      &::before {
        content: '';
        position: absolute;
        left: 0;
        top: 2px;
        bottom: 2px;
        width: 3px;
        border-radius: 2px;
        background: #3a84ff;
      }
    }
    .panel-sub {
      font-size: 12px;
      color: #979ba5;
    }
  }

  .detail-search {
    margin-bottom: 14px;
  }

  .reason {
    display: inline-block;
    max-width: 240px;
    overflow: hidden;
    text-overflow: ellipsis;
    white-space: nowrap;
  }
  .empty {
    padding: 44px 0;
    text-align: center;
    color: #979ba5;
    font-size: 13px;
  }
  .pager {
    padding-top: 14px;
  }
</style>
