<template>
  <BkOrgSelector
    v-model="selectedOrgs"
    :api-base-url="api"
    :tenant-id="tenantId"
    :has-user="hasUser"
    :only-user-selectable="onlyUserSelectable"
    :display-mode="displayMode"
    :display-width="displayWidth"
    @change="handleChange" />
</template>

<script setup lang="ts">
  import BkOrgSelector from '@blueking/bk-org-selector';
  import type { TreeItem } from '@blueking/bk-org-selector';
  import '@blueking/bk-org-selector/vue3/vue3.css';
  import { storeToRefs } from 'pinia';
  import { computed, onBeforeMount, ref, watch } from 'vue';
  import useUserStore from '../store/user';

  const props = withDefaults(
    defineProps<{
      modelValue?: TreeItem[];
      hasUser?: boolean;
      onlyUserSelectable?: boolean;
      displayMode?: 'path' | 'simple' | 'tag';
      displayWidth?: string;
    }>(),
    {
      modelValue: () => [],
      hasUser: true,
      onlyUserSelectable: false,
      displayMode: 'path',
      displayWidth: '240px',
    },
  );

  const emits = defineEmits<(e: 'update:modelValue' | 'change', value: TreeItem[]) => void>();

  const { userInfo } = storeToRefs(useUserStore());
  const api = ref('');

  // 租户 ID（computed 保证 userInfo 异步刷新后能跟随更新）
  const tenantId = computed(() => userInfo.value.tenant_id);
  const selectedOrgs = ref<TreeItem[]>(props.modelValue.slice());

  onBeforeMount(() => {
    api.value = `${(window as any).USER_MAN_HOST}`;
  });

  watch(
    () => props.modelValue,
    (val) => {
      selectedOrgs.value = val.slice();
    },
  );

  const handleChange = (value: TreeItem[]) => {
    selectedOrgs.value = value;
    emits('update:modelValue', value);
    emits('change', value);
  };
</script>
