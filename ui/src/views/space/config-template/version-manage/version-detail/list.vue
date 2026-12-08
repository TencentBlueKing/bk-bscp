<template>
  <bk-table :border="['row']" :data="tableList" :row-class="getRowCls" @row-click="handleSelectVersion">
    <bk-table-column :label="t('版本号')" show-overflow-tooltip>
      <template #default="{ row }">
        <div class="version-name-wrapper">
          <div class="name">{{ row.name }}</div>
          <bk-tag v-if="row.id !== 0 && row.id === latestPublishedId" theme="success">
            latest
          </bk-tag>
          <bk-tag v-if="row.is_draft" theme="info">{{ t('草稿') }}</bk-tag>
          <RightShape v-if="isSelected(row.id)" class="arrow-icon" />
        </div>
      </template>
    </bk-table-column>
  </bk-table>
  <bk-pagination
    :model-value="props.pagination.current"
    class="table-compact-pagination"
    small
    align="right"
    :count="props.pagination.count"
    :limit="props.pagination.limit"
    :show-limit="false"
    :show-total-count="false"
    @change="emits('pageChange', $event)" />
</template>
<script lang="ts" setup>
  import { computed } from 'vue';
  import { useI18n } from 'vue-i18n';
  import { RightShape } from 'bkui-vue/lib/icon';
  import { IPagination } from '../../../../../../types/index';
  import { ITemplateVersionItem } from '../../../../../../types/template';

  const { t } = useI18n();
  const props = defineProps<{
    list: ITemplateVersionItem[];
    pagination: IPagination;
    isCreating: boolean;
    selectedId: number;
  }>();

  const emits = defineEmits(['pageChange', 'select']);

  // 真新建版本时显示「新建版本」伪行，并选中伪行而非基准版本
  const isSelected = (id: number) => (props.isCreating ? id === 0 : id === props.selectedId);

  // latest 只标记第一条正式版本，排除 id=0 的伪行
  const latestPublishedId = computed(() => props.list.find((item) => item.spec && !item.spec.is_draft)?.id ?? 0);

  const tableList = computed(() => {
    const simpleList = props.list.map((item: ITemplateVersionItem) => {
      const { id, spec } = item;
      return { id, name: spec?.revision_name || '', is_draft: !!spec?.is_draft };
    });
    if (props.isCreating) {
      simpleList.unshift({ id: 0, name: t('新建版本'), is_draft: false });
    }
    return simpleList;
  });

  const getRowCls = (data: { id: number; name: string }) => (isSelected(data.id) ? 'selected' : '');

  const handleSelectVersion = (event: Event | undefined, data: { id: number; name: string }) => {
    emits('select', data.id);
  };
</script>
<style scoped lang="scss">
  .version-name-wrapper {
    display: flex;
    align-items: center;
    position: relative;
    width: 100%;
    padding-right: 5px;
    .name {
      color: #3a84ff;
      margin-right: 8px;
    }
    .arrow-icon {
      position: absolute;
      top: 15px;
      right: -10px;
      font-size: 12px;
      color: #3a84ff;
    }
  }
  .bk-table {
    :deep(.bk-table-body) {
      tr {
        cursor: pointer;
        &.selected td {
          background: #e1ecff !important;
        }
      }
    }
  }
  .table-compact-pagination {
    margin-top: 16px;
  }
</style>
