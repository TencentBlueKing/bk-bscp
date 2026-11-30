<template>
  <DatePicker
    v-model="timeRange"
    :timezone="timezone"
    :common-use-list="commonUseList"
    :need-timezone="false"
    :enable-format-click="false"
    default-format="YYYY-MM-DD HH:mm:ss"
    @update:model-value="handleChange" />
</template>

<script setup lang="ts">
  import { computed, onMounted, ref, watch } from 'vue';
  import { storeToRefs } from 'pinia';
  import DatePicker, { type DateValue, transformDateRange2Dayjs } from '@blueking/date-picker';
  import '@blueking/date-picker/vue3/vue3.css';
  import useUserStore from '../../../../store/user';

  const emits = defineEmits(['change']);

  // 后端按 RFC3339 解析（time.Parse），需带时区偏移，如 2026-11-25T17:19:37+08:00；
  // 组件 v-model 输出的是相对表达式或时间戳，不能直接透传
  const BACKEND_FORMAT = 'YYYY-MM-DDTHH:mm:ssZ';
  const { userInfo } = storeToRefs(useUserStore());
  // 时区由用户信息（IANA 格式）单向决定，用户不可修改
  const timezone = computed(() => userInfo.value.time_zone || 'Asia/Shanghai');
  const timeRange = ref<DateValue>(['now-7d/d', 'now']);
  const commonUseList = ref<DateValue[]>([
    ['now/d', 'now/d'],
    ['now-1d/d', 'now-1d/d'],
    ['now-7d/d', 'now'],
    ['now/d', 'now'],
    ['now-30d/d', 'now'],
  ]);

  const formatRange = (value: DateValue) =>
    transformDateRange2Dayjs(value, timezone.value).map((item) => item?.format(BACKEND_FORMAT) ?? '');

  // 记录上次发出的时间范围，避免首屏时 timezone 由默认值变为用户时区与 onMounted 各触发一次重复 change
  let lastEmittedRange = '';
  const emitChange = (value: DateValue) => {
    const range = formatRange(value);
    const key = range.join(',');
    if (key === lastEmittedRange) return;
    lastEmittedRange = key;
    emits('change', range);
  };

  const handleChange = (
    _value: DateValue | undefined,
    _info: unknown,
    rawVal: DateValue,
  ) => {
    emitChange(rawVal);
  };

  // 切换时区后按新时区重新格式化，保持发给后端的时间与选择一致
  watch(timezone, () => {
    emitChange(timeRange.value);
  });

  onMounted(() => {
    emitChange(timeRange.value);
  });
</script>

<style scoped lang="scss">
  :deep(.bk-date-picker) {
    width: 240px;
  }
</style>
