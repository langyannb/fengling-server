<script setup lang="tsx">
import { onActivated, onMounted, ref } from 'vue';
import { NButton, NDataTable, NInput, NPagination, NSelect, NSpace, NTag } from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import { fetchCleanVideo, fetchDeleteVideoMessage, fetchGetVideoConfig, fetchGetVideoMessages, fetchGetVideoUsage, fetchUpdateVideoConfig } from '@/service/api';

defineOptions({ name: 'ManageVideoMessages' });

const loading = ref(false);
const items = ref<Api.Misc.VideoMessage[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(10);
const source = ref<'' | 'group' | 'pm'>('');

const configLoading = ref(false);
const configSaving = ref(false);
const config = ref<Api.Misc.VideoConfig>({ enabled: false, max_mb: 100 });
const usage = ref<Api.Misc.VideoUsage | null>(null);
const usageLoading = ref(false);

async function loadUsage() {
  usageLoading.value = true;
  const { data, error } = await fetchGetVideoUsage();
  usageLoading.value = false;

  if (!error && data) usage.value = data;
}

function cleanVideos(mode: 'over_limit' | 'all') {
  const text =
    mode === 'all'
      ? `将清空全部 ${usage.value?.count ?? 0} 条视频（消息保留，只清视频内容），此操作不可撤销。`
      : `将按总容量上限和保留天数清理最旧的视频，当前共 ${usage.value?.count ?? 0} 条 / ${usage.value?.total_mb ?? 0} MB。`;

  window.$dialog?.warning({
    title: mode === 'all' ? '清空全部视频' : '清理超限视频',
    content: text,
    positiveText: '清理',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { data, error } = await fetchCleanVideo(mode);

      if (error || !data) {
        window.$message?.error('清理失败');
        return;
      }

      window.$message?.success(`已清理 ${data.deleted} 条，释放 ${data.freed_mb} MB`);
      usage.value = data.usage;
      getData();
    }
  });
}

async function loadConfig() {
  configLoading.value = true;
  const { data, error } = await fetchGetVideoConfig();

  if (!error && data) config.value = data;
  else window.$message?.error('视频配置加载失败');

  configLoading.value = false;
}

async function saveConfig() {
  configSaving.value = true;
  const { error } = await fetchUpdateVideoConfig({ ...config.value });
  configSaving.value = false;

  if (error) {
    window.$message?.error('保存失败');
    return;
  }

  window.$message?.success('保存成功');
}

const sourceOptions = [
  { label: '全部来源', value: '' },
  { label: '群消息', value: 'group' },
  { label: '私聊', value: 'pm' }
];

function senderName(row: Api.Misc.VideoMessage) {
  return row.nickname || row.username || `#${row.user_id}`;
}

function openVideo(row: Api.Misc.VideoMessage) {
  window.open(row.video, '_blank', 'noopener');
}

function sizeText(bytes: number) {
  if (!bytes) return '—';
  return `${(bytes / 1024 / 1024).toFixed(1)} MB`;
}

async function getData() {
  loading.value = true;

  const { data, error } = await fetchGetVideoMessages({
    page: page.value,
    pageSize: pageSize.value,
    source: source.value
  });

  if (!error && data) {
    items.value = data.items;
    total.value = data.total;
  } else {
    window.$message?.error('加载失败');
  }

  loading.value = false;
}

function handleSearch() {
  page.value = 1;
  getData();
}

function handleDelete(row: Api.Misc.VideoMessage) {
  window.$dialog?.warning({
    title: '删除视频消息',
    content: `确定删除这条${row.source === 'group' ? '群' : '私聊'}视频消息吗？会同时删除整条消息。`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { error, data } = await fetchDeleteVideoMessage(row.source, row.id);

      if (error || !data) {
        window.$message?.error('删除失败');
        return;
      }

      window.$message?.success('已删除');
      getData();
      loadUsage();
    }
  });
}

const columns: DataTableColumns<Api.Misc.VideoMessage> = [
  {
    key: 'source',
    title: '来源',
    width: 90,
    align: 'center',
    render: row => (
      <NTag type={row.source === 'group' ? 'info' : 'default'} size="small">
        {row.source === 'group' ? '群' : '私聊'}
      </NTag>
    )
  },
  { key: 'sender', title: '发送者', width: 130, render: row => senderName(row) },
  { key: 'target_id', title: '目标 ID', width: 100, align: 'right' },
  { key: 'video_duration', title: '时长', width: 90, align: 'right', render: row => `${row.video_duration}s` },
  { key: 'video_size', title: '大小', width: 100, align: 'right', render: row => sizeText(row.video_size) },
  { key: 'created_at', title: '时间', width: 160, render: row => row.created_at.slice(0, 16) },
  {
    key: 'operate',
    title: '操作',
    width: 130,
    align: 'center',
    render: row => (
      <NSpace justify="center" size={6}>
        <NButton size="small" onClick={() => openVideo(row)}>
          打开
        </NButton>
        <NButton type="error" ghost size="small" onClick={() => handleDelete(row)}>
          删除
        </NButton>
      </NSpace>
    )
  }
];

onMounted(() => {
  loadConfig();
  loadUsage();
  getData();
});
onActivated(getData);
</script>

<template>
  <div class="p-16px">
    <NCard title="视频配置" :bordered="false" size="small" class="mb-16px">
      <NSpin :show="configLoading">
        <NSpace align="center" :size="24">
          <NSpace align="center">
            <span>启用视频</span>
            <NSwitch v-model:value="config.enabled" />
          </NSpace>
          <NSpace align="center">
            <span>最大体积</span>
            <NInputNumber v-model:value="config.max_mb" :min="1" :max="2048" style="width: 140px" />
            <span class="op-60">MB</span>
          </NSpace>
          <NButton type="primary" :loading="configSaving" @click="saveConfig">保存配置</NButton>
        </NSpace>
      </NSpin>

      <NDivider />
      <NSpin :show="usageLoading">
        <div class="mb-8px flex flex-wrap gap-16px text-13px">
          <span>视频条数：{{ usage?.count ?? 0 }}</span>
          <span>占用：{{ usage?.total_mb ?? 0 }} MB</span>
          <span>最大单条：{{ usage?.max_mb ?? 0 }} MB</span>
          <span>已清理：{{ usage?.cleaned_count ?? 0 }}</span>
          <span>最旧：{{ usage?.oldest_at ? usage.oldest_at.slice(0, 16) : '—' }}</span>
        </div>
        <NSpace>
          <NButton size="small" type="warning" ghost @click="cleanVideos('over_limit')">清理超限/过期</NButton>
          <NButton size="small" type="error" ghost @click="cleanVideos('all')">清空全部视频</NButton>
          <NButton size="small" @click="loadUsage">刷新用量</NButton>
        </NSpace>
      </NSpin>
    </NCard>

    <NCard title="视频消息" :bordered="false" size="small">
      <NSpace class="mb-16px" align="center">
        <NSelect v-model:value="source" :options="sourceOptions" style="width: 140px" @update:value="handleSearch" />
        <NButton type="primary" @click="handleSearch">筛选</NButton>
      </NSpace>

      <div class="flex flex-col gap-8px md:hidden">
        <div v-for="row in items" :key="`${row.source}-${row.id}`" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
          <div class="flex items-center justify-between gap-8px">
            <span class="truncate font-medium">{{ senderName(row) }}</span>
            <NTag :type="row.source === 'group' ? 'info' : 'default'" size="tiny">
              {{ row.source === 'group' ? '群' : '私聊' }}
            </NTag>
          </div>
          <div class="mt-4px text-12px op-60">
            目标 {{ row.target_id }} · {{ row.video_duration }}s · {{ sizeText(row.video_size) }} ·
            {{ row.created_at.slice(0, 16) }}
          </div>
          <div class="mt-8px flex justify-end gap-8px">
            <NButton size="tiny" @click="openVideo(row)">打开</NButton>
            <NButton size="tiny" type="error" ghost @click="handleDelete(row)">删除</NButton>
          </div>
        </div>
        <div v-if="!items.length" class="py-24px text-center op-60">暂无数据</div>
      </div>

      <div class="hidden md:block">
        <NDataTable
          :columns="columns"
          :data="items"
          :loading="loading"
          :row-key="row => `${row.source}-${row.id}`"
          :bordered="false"
          size="small"
        />
      </div>

      <div class="mt-16px flex justify-end">
        <NPagination
          v-model:page="page"
          v-model:page-size="pageSize"
          :item-count="total"
          :page-sizes="[10, 20, 50]"
          :prefix="() => `共 ${total} 条`"
          @update:page="getData"
          @update:page-size="handleSearch"
        />
      </div>
    </NCard>
  </div>
</template>

<style scoped></style>
