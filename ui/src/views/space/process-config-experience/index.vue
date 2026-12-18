<template>
  <div class="experience">
    <div class="title">{{ t('开启进程与配置管理') }}</div>
    <div class="desc">{{ t('开启进程配置管理后，会触发全量进程状态同步，请耐心等待同步完成后再开始操作') }}</div>
    <bk-button theme="primary" :loading="loading" @click="start">{{ t('开始体验') }}</bk-button>
  </div>
</template>

<script setup lang="ts">
  import { computed, onMounted, ref } from 'vue';
  import { useRouter } from 'vue-router';
  import { storeToRefs } from 'pinia';
  import { useI18n } from 'vue-i18n';
  import useGlobalStore from '../../../store/global';
  import { enableProcessConfigView, getSpaceFeatureFlag } from '../../../api';

  const { t } = useI18n();
  const router = useRouter();
  const globalStore = useGlobalStore();
  const { spaceId, spaceList, spaceFeatureFlags } = storeToRefs(globalStore);
  const loading = ref(false);

  const bizName = computed(
    () => spaceList.value.find((item) => item.space_id === spaceId.value)?.space_name || '',
  );

  const enterProcess = () => {
    router.replace({ name: 'process-management', params: { spaceId: spaceId.value } });
  };

  onMounted(() => {
    if (spaceFeatureFlags.value.PROCESS_CONFIG_ENABLED === false) {
      router.replace('/');
      return;
    }
    if (spaceFeatureFlags.value.PROCESS_CONFIG_VIEW) {
      enterProcess();
    }
  });

  const start = async () => {
    loading.value = true;
    try {
      await enableProcessConfigView(spaceId.value, bizName.value);
      spaceFeatureFlags.value = await getSpaceFeatureFlag(spaceId.value);
      enterProcess();
    } finally {
      loading.value = false;
    }
  };
</script>

<style lang="scss" scoped>
  .experience {
    display: flex;
    flex-direction: column;
    align-items: center;
    padding-top: 160px;
    .title {
      font-size: 16px;
      color: #313238;
      line-height: 24px;
    }
    .desc {
      max-width: 480px;
      margin: 8px 0 24px;
      font-size: 12px;
      color: #979ba5;
      line-height: 20px;
      text-align: center;
    }
  }
</style>
