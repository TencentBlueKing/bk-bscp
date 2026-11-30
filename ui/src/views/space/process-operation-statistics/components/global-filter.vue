<template>
  <section class="panel global-filter">
    <div class="filter-row">
      <div class="field">
        <label>{{ t('时间范围') }}</label>
        <DateRangePicker @change="handleTimeChange" />
      </div>
      <div class="field">
        <label>
          {{ t('组织架构') }}
          <span class="hint">{{ t('人员为空代表查看所有执行者任务') }}</span>
        </label>
        <OrgSelector v-model="selectedOrgs" only-user-selectable @change="handleOrgChange" />
      </div>
    </div>
  </section>
</template>

<script setup lang="ts">
  import type { TreeItem } from '@blueking/bk-org-selector';
  import { ref } from 'vue';
  import { useI18n } from 'vue-i18n';
  import OrgSelector from '../../../../components/org-selector.vue';
  import DateRangePicker from './date-range-picker.vue';

  const { t } = useI18n();
  const emits = defineEmits<{
    change: [value: string[]];
    'org-change': [value: string[]];
  }>();

  const selectedOrgs = ref<TreeItem[]>([]);

  const handleTimeChange = (value: string[]) => {
    emits('change', value);
  };

  // 接口按执行者账号（creators）过滤，因此只取人员节点的账号并去重
  const handleOrgChange = (value: TreeItem[]) => {
    const creators = [
      ...new Set(
        value
          .filter((item) => item.type === 'user' || item.type === 'virtual')
          .map((item) => item.bk_username || item.login_name)
          .filter((name): name is string => Boolean(name)),
      ),
    ];
    emits('org-change', creators);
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
    .hint {
      font-size: 12px;
      color: #9aa5b8;
    }
    :deep(.bk-input) {
      width: 240px;
    }
  }
</style>
