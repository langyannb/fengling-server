<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { fetchGetUcStatus } from '@/service/api';

defineOptions({ name: 'ManageUc' });

const loading = ref(false);
const loadError = ref(false);
const status = ref<Api.Misc.UcStatus | null>(null);

async function load() {
  loading.value = true;
  loadError.value = false;

  const { data, error } = await fetchGetUcStatus();

  if (!error && data) status.value = data;
  else loadError.value = true;

  loading.value = false;
}
</script>

<template>
  <div class="p-16px">
    <NCard title="UC 网盘" :bordered="false" size="small">
      <NSpin :show="loading">
        <NAlert v-if="loadError" type="error" class="mb-16px">
          状态加载失败
          <NButton text type="primary" class="ml-8px" @click="load">重试</NButton>
        </NAlert>

        <NAlert type="info" :bordered="false" class="mb-16px">
          UC 分享链接的登录与解析由旧站 `uc.php` 维护（9845），本页只读展示凭据状态，避免两套 Cookie 互相覆盖。
        </NAlert>

        <NDescriptions v-if="status" :column="1" label-placement="left" bordered size="small">
          <NDescriptionsItem label="登录状态">
            <NTag :type="status.configured ? 'success' : 'default'" size="small">
              {{ status.configured ? '已配置凭据' : '未配置' }}
            </NTag>
          </NDescriptionsItem>
          <NDescriptionsItem label="凭据大小">
            {{ status.cookie_len ? `${status.cookie_len} 字节` : '—' }}
          </NDescriptionsItem>
          <NDescriptionsItem label="更新时间">{{ status.updated_at || '—' }}</NDescriptionsItem>
        </NDescriptions>

        <div class="mt-16px">
          <NButton :disabled="loading" @click="load">刷新状态</NButton>
        </div>

        <div class="mt-24px">
          <div class="mb-8px font-medium">说明</div>
          <ul class="list-disc pl-20px text-14px leading-7 op-80">
            <li>扫码登录入口在旧后台（9845）的 UC 网盘页面。</li>
            <li>Cookie 只保存在服务器本地，后台不会展示明文。</li>
            <li>解析报「未登录」时需在旧后台重新扫码。</li>
          </ul>
        </div>
      </NSpin>
    </NCard>
  </div>
</template>

<style scoped></style>
