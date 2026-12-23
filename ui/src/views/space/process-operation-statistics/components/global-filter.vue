<template>
  <section class="panel global-filter">
    <div class="filter-row">
      <div class="field">
        <label>{{ t('时间范围') }}</label>
        <DateRangePicker @change="handleTimeChange" />
      </div>
      <div class="field">
        <label>{{ t('业务') }}</label>
        <bk-select
          :model-value="bizIds"
          multiple
          filterable
          :clearable="true"
          :placeholder="t('请选择业务')"
          @change="handleBizChange">
          <bk-option
            v-for="biz in sortedSpaceList"
            :key="biz.space_id"
            :id="biz.space_id"
            :name="biz.space_name" />
        </bk-select>
      </div>
      <div class="field">
        <label>{{ t('人员') }}</label>
        <bk-select
          :model-value="creators"
          multiple
          filterable
          :clearable="true"
          :placeholder="t('请选择人员')"
          @change="handleCreatorChange">
          <bk-option
            v-for="item in creatorOptions"
            :key="item.id"
            :id="item.id"
            :name="item.name" />
        </bk-select>
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
  import { storeToRefs } from 'pinia';
  import { computed } from 'vue';
  import { useI18n } from 'vue-i18n';
  import useGlobalStore from '../../../../store/global';
  import type { IFilterOption } from '../../../../types/process-operation-statistics';
  import DateRangePicker from './date-range-picker.vue';

  const { t } = useI18n();
  const { spaceList } = storeToRefs(useGlobalStore());

  // 有权限的业务排在前面，无权限的排在后面；组内保持原有顺序
  const sortedSpaceList = computed(() => {
    const permitted: typeof spaceList.value = [];
    const rest: typeof spaceList.value = [];
    spaceList.value.forEach((item) => {
      (item.permission ? permitted : rest).push(item);
    });
    return [...permitted, ...rest];
  });

  withDefaults(
    defineProps<{
      bizIds?: string[];
      creators?: string[];
      creatorOptions?: IFilterOption[];
    }>(),
    {
      bizIds: () => [],
      creators: () => [],
      creatorOptions: () => [],
    },
  );

  const emits = defineEmits<{
    change: [value: string[]];
    'biz-change': [value: string[]];
    'creator-change': [value: string[]];
  }>();

  const handleTimeChange = (value: string[]) => {
    emits('change', value);
  };

  const handleBizChange = (value: string[]) => {
    emits('biz-change', value);
  };

  const handleCreatorChange = (value: string[]) => {
    emits('creator-change', value);
  };
</script>

<style scoped lang="scss">
  .global-filter {
    background: #fff;
    border: 1px solid #e6eaf2;
    border-radius: 6px;
    padding: 18px 22px 20px;
    margin-bottom: 16px;
  }
  .filter-row {
    display: flex;
    flex-wrap: wrap;
    align-items: flex-end;
    gap: 20px 24px;
  }
  .field {
    display: flex;
    flex-direction: column;
    gap: 6px;
    label {
      font-size: 12px;
      color: #5b6577;
    }
    :deep(.bk-select),
    :deep(.bk-input) {
      width: 240px;
    }
  }
</style>
