<template>
  <!-- SIT（ESB）环境无法使用新版组织选择器，复用 user-selector 的旧版 ESB 人员选择器 -->
  <div v-if="useEsb" class="esb-org-selector" :style="{ width: displayWidth }">
    <UserSelector
      :is-error="false"
      :model-value="esbUserNames"
      @change="handleEsbChange" />
  </div>
  <BkOrgSelector
    v-else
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
  import { isUserManUseEsb } from '../utils/global';
  import UserSelector from './user-selector/index.vue';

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

  const useEsb = isUserManUseEsb();

  // 租户 ID（computed 保证 userInfo 异步刷新后能跟随更新）
  const tenantId = computed(() => userInfo.value.tenant_id || 'default');
  const selectedOrgs = ref<TreeItem[]>(props.modelValue.slice());

  // 旧版人员选择器使用用户名数组，与 TreeItem[] 互转以保持对外接口不变
  const esbUserNames = computed(() =>
    selectedOrgs.value
      .map((item) => item.bk_username || item.login_name)
      .filter((name): name is string => Boolean(name)),
  );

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

  const handleEsbChange = (value: string[]) => {
    const treeItems: TreeItem[] = value.map((username) => ({
      id: username,
      type: 'user',
      bk_username: username,
    }));
    selectedOrgs.value = treeItems;
    emits('update:modelValue', treeItems);
    emits('change', treeItems);
  };
</script>

<style scoped lang="scss">
  .esb-org-selector {
    display: flex;

    :deep(.user-selector) {
      width: 100%;
    }
  }
</style>
