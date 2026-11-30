<template>
  <section class="panel analysis">
    <div class="panel-head">
      <h2>{{ t('分析') }}</h2>
      <span class="panel-sub">{{ t('按错误码执行者业务维度聚合失败实例数') }}</span>
    </div>
    <div class="charts">
      <div v-for="chart in charts" :key="chart.key" class="chart-card">
        <h3>{{ chart.title }}</h3>
        <PieChart v-if="chart.data.length" :data="chart.data" />
        <bk-exception
          v-else
          class="exception-wrap-item exception-part"
          type="empty"
          scene="part"
          :description="t('暂无数据')">
          <template #type>
            <span class="bk-bscp-icon icon-pie-chart exception-icon" />
          </template>
        </bk-exception>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
  import { computed } from 'vue';
  import { useI18n } from 'vue-i18n';
  import PieChart from './pie-chart.vue';
  import type { IPieDatum } from '../../../../types/process-operation-statistics';

  const props = defineProps<{
    errorCodeData: IPieDatum[];
    creatorData: IPieDatum[];
    businessData: IPieDatum[];
  }>();

  const { t } = useI18n();

  const charts = computed(() => [
    { key: 'errorCode', title: t('错误码分布'), data: props.errorCodeData },
    { key: 'creator', title: t('错误数量人员分布'), data: props.creatorData },
    { key: 'business', title: t('业务失败分布'), data: props.businessData },
  ]);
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
  .charts {
    display: grid;
    grid-template-columns: repeat(3, 1fr);
    gap: 16px;
  }
  .chart-card {
    border: 1px solid #e9edf5;
    border-radius: 6px;
    padding: 14px 16px 10px;
    h3 {
      margin: 0 0 6px;
      font-size: 13px;
      font-weight: 500;
      color: #313238;
      display: flex;
      align-items: center;
      gap: 8px;
    }
    :deep(.bk-exception) {
      height: 210px;
      justify-content: center;
    }
    .exception-icon {
      font-size: 49px;
      color: #dee0e3;
    }
  }
  @media (max-width: 1200px) {
    .charts {
      grid-template-columns: repeat(2, 1fr);
    }
  }
  @media (max-width: 900px) {
    .charts {
      grid-template-columns: 1fr;
    }
  }
</style>
