<template>
  <!-- ESB 关闭用新版人员选择器，开启用旧版 ESB 人员选择器 -->
  <BkUserSelector
    v-if="!useEsb"
    :model-value="modelValue"
    :api-base-url="api"
    :tenant-id="tenantId"
    :multiple="true"
    :draggable="true"
    @change="handleUsersChange" />
  <BkMemberSelector
    v-else
    :model-value="modelValue"
    :api="api"
    :class="{ 'input-error': isError }"
    @change="emits('change', $event)">
    <template v-for="(obj, name) in $slots" #[name]="data">
      <slot :name="name" v-bind="data" />
    </template>
  </BkMemberSelector>
</template>

<script lang="ts" setup>
  import BkUserSelector from '@blueking/bk-user-selector';
  import BkMemberSelector from './user-selector-origin/index';
  import '@blueking/bk-user-selector/vue3/vue3.css';
  import { computed, ref, onBeforeMount } from 'vue';
  import useUserStore from '../../store/user';
  import { storeToRefs } from 'pinia';
  import { ITenantUser } from '../../../types/index';
  import { isUserManUseEsb } from '../../utils/global';

  withDefaults(
    defineProps<{
      isError: boolean;
      modelValue: string[];
    }>(),
    {},
  );

  const { userInfo } = storeToRefs(useUserStore());

  const emits = defineEmits(['change']);
  const api = ref(''); // API 基础路径

  // 单租户登录信息不带 tenant_id。选择器在租户 ID 为空时不会发查询，直接显示无匹配人员。
  const tenantId = computed(() => userInfo.value.tenant_id || 'default');

  const useEsb = isUserManUseEsb();

  onBeforeMount(() => {
    if (useEsb) {
      api.value = `${(window as any).USER_MAN_HOST}/fs_list_users/?app_code=bk-magicbox&page_size=1000&page=1`;
    } else {
      api.value = `${(window as any).USER_MAN_HOST}`;
    }
  });

  // 处理多选模式下的值变化
  const handleUsersChange = (users: ITenantUser[]) => {
    const userList = users.map((user: ITenantUser) => user.bk_username);
    emits('change', userList);
  };
</script>

<style lang="scss" scoped>
  .input-error {
    :deep(.user-selector-layout) {
      .user-selector-container {
        transition: all 0.3s;
        border-color: #ea3636;
      }
    }
  }
</style>
