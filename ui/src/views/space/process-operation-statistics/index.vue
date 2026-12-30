<template>
  <section class="process-operation-statistics-page">
    <GlobalFilter
      :biz-ids="bizIds"
      :creators="creators"
      :creator-options="creatorOptions"
      @change="handleFilterChange"
      @biz-change="handleBizChange"
      @creator-change="handleCreatorChange" />
    <bk-loading :loading="statisticsLoading" class="statistics-loading">
      <AnalysisCharts
        :error-code-data="errorCodeData"
        :creator-data="creatorData"
        :business-data="businessData" />
      <OverviewCards :cards="overviewCards" />
    </bk-loading>
    <DetailTable :time-range="timeRange" :creators="creators" :biz-ids="bizIds" />
  </section>
</template>

<script setup lang="ts">
  import { computed, onBeforeUnmount, onMounted, ref } from 'vue';
  import { storeToRefs } from 'pinia';
  import { useI18n } from 'vue-i18n';
  import { debounce } from 'lodash';
  import { getTaskBatchStatistics } from '../../../api/task';
  import useGlobalStore from '../../../store/global';
  import useUserPreference from '../../../utils/hooks/use-user-preference';
  import type {
    IDistributionItem,
    IFilterOption,
    IOverviewCard,
    IPieDatum,
    ITaskBatchStatistics,
  } from '../../../types/process-operation-statistics';
  import GlobalFilter from './components/global-filter.vue';
  import AnalysisCharts from './components/analysis-charts.vue';
  import OverviewCards from './components/overview-cards.vue';
  import DetailTable from './components/detail-table.vue';

  const { t } = useI18n();

  const { spaceList } = storeToRefs(useGlobalStore());
  const preference = useUserPreference('process-operation-statistics');

  // 从本机偏好恢复业务勾选，并与当前可见业务求交集，剔除已失效或无权限的 ID
  const restoreBizIds = (): string[] => {
    const saved = preference.read<string[]>('bizIds');
    if (!Array.isArray(saved)) return [];
    const validIds = new Set(spaceList.value.map((item) => item.space_id));
    return [...new Set(saved.filter((id) => typeof id === 'string' && validIds.has(id)))];
  };

  const timeRange = ref<string[]>(['now-7d/d', 'now']);
  const creators = ref<string[]>([]);
  const bizIds = ref<string[]>(restoreBizIds());
  const statistics = ref<ITaskBatchStatistics | null>(null);
  const statisticsLoading = ref(false);
  let requestId = 0;
  let abortController: AbortController | null = null;

  const PIE_COLORS = ['#3A84FF', '#8FD14F', '#FFB400', '#F26E6E', '#9AA5B8'];

  const toPieData = (items: IDistributionItem[] = []): IPieDatum[] =>
    items.map((item, index) => ({
      name: item.name,
      value: item.value,
      color: PIE_COLORS[index % PIE_COLORS.length],
    }));

  const overviewCards = computed<IOverviewCard[]>(() => [
    {
      title: t('执行失败实例数'),
      value: statistics.value?.overview?.failed ?? 0,
      sub: t('失败实例数'),
      tone: 'warn',
    },
    {
      title: t('执行实例总数'),
      value: statistics.value?.overview?.total ?? 0,
      sub: t('实例总数'),
      tone: 'muted',
    },
  ]);

  // 概览与三张饼图共用同一次接口返回的数据
  const errorCodeData = computed(() => toPieData(statistics.value?.error_codes));
  const creatorData = computed(() => toPieData(statistics.value?.creators));
  const businessData = computed(() => toPieData(statistics.value?.businesses));
  // 人员过滤项下拉选项来自统计接口返回的 task_creators（账号数组）
  const creatorOptions = computed<IFilterOption[]>(() =>
    (statistics.value?.task_creators ?? []).map((name) => ({ id: name, name })),
  );

  const fetchStatistics = async () => {
    // 取消上一次尚未返回的在途请求，避免旧响应覆盖新数据、同时减轻后端压力
    abortController?.abort();
    abortController = new AbortController();
    requestId += 1;
    const currentId = requestId;
    statisticsLoading.value = true;
    try {
      const res = await getTaskBatchStatistics(
        {
          time_range_start: timeRange.value[0],
          time_range_end: timeRange.value[1],
          creators: creators.value,
          biz_ids: bizIds.value,
        },
        abortController.signal,
      );
      if (currentId === requestId) {
        statistics.value = res ?? null;
      }
    } catch {
      // 错误提示由请求拦截器统一处理（含取消请求），此处保留上一次的数据
    } finally {
      // 仅最后一次请求可关闭 loading，避免旧请求返回误关新请求的遮罩
      if (currentId === requestId) {
        statisticsLoading.value = false;
      }
    }
  };

  // 筛选条件快速连续变化时只发最后一次请求，减轻后端压力
  const debouncedFetchStatistics = debounce(fetchStatistics, 300);

  const handleFilterChange = (value: string[]) => {
    timeRange.value = value;
    debouncedFetchStatistics();
  };

  // 人员变化后按执行者重新统计，明细表由 creators 变化联动刷新
  const handleCreatorChange = (value: string[]) => {
    creators.value = value;
    debouncedFetchStatistics();
  };

  // 业务变化后按业务重新统计并记住选择，明细表由 bizIds 变化联动刷新
  const handleBizChange = (value: string[]) => {
    bizIds.value = value;
    preference.write('bizIds', value);
    debouncedFetchStatistics();
  };

  // 同一浏览器多标签页间同步业务偏好，避免各标签勾选不一致
  const handleStorage = (event: StorageEvent) => {
    if (event.key !== preference.keyOf('bizIds')) return;
    const next = restoreBizIds();
    if (next.join(',') === bizIds.value.join(',')) return;
    bizIds.value = next;
    debouncedFetchStatistics();
  };

  onMounted(() => window.addEventListener('storage', handleStorage));
  onBeforeUnmount(() => {
    window.removeEventListener('storage', handleStorage);
    debouncedFetchStatistics.cancel();
    abortController?.abort();
  });
</script>

<style scoped lang="scss">
  .process-operation-statistics-page {
    display: flex;
    flex-direction: column;
    height: 100%;
    padding: 24px;
    background: #f5f7fa;
    overflow: auto;

    > .global-filter,
    > .statistics-loading {
      flex: none;
    }

    .statistics-loading {
      min-height: 200px;
    }
  }
</style>
