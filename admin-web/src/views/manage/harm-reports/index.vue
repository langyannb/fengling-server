<script setup lang="tsx">
import { computed, onActivated, onMounted, ref } from 'vue';
import { NButton, NDataTable, NDrawer, NDrawerContent, NInput, NPagination, NSelect, NSpace, NTag } from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import { useMediaQuery } from '@vueuse/core';
import { fetchGetHarmReports, fetchUpdateHarmStatus } from '@/service/api';

defineOptions({ name: 'ManageHarmReports' });

const isMobile = useMediaQuery('(max-width: 767px)');
const drawerWidth = computed(() => (isMobile.value ? '100vw' : 560));

const loading = ref(false);
const items = ref<Api.Misc.HarmReport[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(10);
const keyword = ref('');
const status = ref<number | ''>('');

const showDetail = ref(false);
const detail = ref<Api.Misc.HarmReport | null>(null);

const statusOptions = [
  { label: '全部状态', value: '' },
  { label: '未处理', value: 0 },
  { label: '已处理', value: 1 },
  { label: '忽略', value: 2 }
];

const statusLabels: Record<number, string> = { 0: '未处理', 1: '已处理', 2: '忽略' };

async function getData() {
  loading.value = true;

  const { data, error } = await fetchGetHarmReports({
    page: page.value,
    pageSize: pageSize.value,
    keyword: keyword.value || undefined,
    status: status.value === '' ? null : status.value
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

async function updateStatus(row: Api.Misc.HarmReport, next: number) {
  const { error } = await fetchUpdateHarmStatus(row.id, next);

  if (error) {
    window.$message?.error('更新失败');
    return;
  }

  window.$message?.success('状态已更新');
  row.status = next;
}

function openDetail(row: Api.Misc.HarmReport) {
  detail.value = row;
  showDetail.value = true;
}

const columns: DataTableColumns<Api.Misc.HarmReport> = [
  { key: 'app_name', title: '软件', width: 140, ellipsis: { tooltip: true } },
  { key: 'content', title: '反馈内容', minWidth: 240, ellipsis: { tooltip: true }, render: row => row.content || '-' },
  { key: 'contact', title: '联系方式', width: 140, ellipsis: { tooltip: true }, render: row => row.contact || '-' },
  {
    key: 'status',
    title: '状态',
    width: 90,
    align: 'center',
    render: row => (
      <NTag type={row.status === 0 ? 'warning' : row.status === 1 ? 'success' : 'default'} size="small">
        {statusLabels[row.status] || row.status}
      </NTag>
    )
  },
  { key: 'created_at', title: '时间', width: 160, render: row => row.created_at.slice(0, 16) },
  {
    key: 'operate',
    title: '操作',
    width: 170,
    align: 'center',
    render: row => (
      <NSpace justify="center" size={6}>
        <NButton type="primary" ghost size="small" onClick={() => openDetail(row)}>
          详情
        </NButton>
        <NButton
          size="small"
          onClick={() => updateStatus(row, row.status === 0 ? 1 : 0)}
        >
          {row.status === 0 ? '标为已处理' : '标为未处理'}
        </NButton>
      </NSpace>
    )
  }
];

onMounted(getData);
onActivated(getData);
</script>

<template>
  <div class="p-16px">
    <NCard title="和谐反馈" :bordered="false" size="small">
      <NSpace class="mb-16px" align="center">
        <NInput
          v-model:value="keyword"
          placeholder="搜索软件/内容"
          clearable
          style="width: 220px"
          @keyup.enter="handleSearch"
          @clear="handleSearch"
        />
        <NSelect v-model:value="status" :options="statusOptions" style="width: 130px" @update:value="handleSearch" />
        <NButton type="primary" @click="handleSearch">搜索</NButton>
      </NSpace>

      <div class="flex flex-col gap-8px md:hidden">
        <div v-for="row in items" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
          <div class="flex items-center justify-between gap-8px">
            <span class="truncate font-medium">{{ row.app_name || '未关联软件' }}</span>
            <NTag :type="row.status === 0 ? 'warning' : row.status === 1 ? 'success' : 'default'" size="tiny">
              {{ statusLabels[row.status] || row.status }}
            </NTag>
          </div>
          <div class="mt-4px line-clamp-2 text-12px">{{ row.content }}</div>
          <div class="mt-4px text-12px op-60">{{ row.contact || '无联系方式' }} · {{ row.created_at.slice(0, 16) }}</div>
          <div class="mt-8px flex justify-end gap-8px">
            <NButton size="tiny" @click="openDetail(row)">详情</NButton>
            <NButton size="tiny" @click="updateStatus(row, row.status === 0 ? 1 : 0)">
              {{ row.status === 0 ? '标为已处理' : '标为未处理' }}
            </NButton>
          </div>
        </div>
        <div v-if="!items.length" class="py-24px text-center op-60">暂无数据</div>
      </div>

      <div class="hidden md:block">
        <NDataTable
          :columns="columns"
          :data="items"
          :loading="loading"
          :row-key="row => row.id"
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

    <NDrawer v-model:show="showDetail" :width="drawerWidth">
      <NDrawerContent title="反馈详情" closable>
        <NDescriptions v-if="detail" :column="1" label-placement="left" bordered size="small">
          <NDescriptionsItem label="软件">{{ detail.app_name || '-' }}</NDescriptionsItem>
          <NDescriptionsItem label="联系方式">{{ detail.contact || '-' }}</NDescriptionsItem>
          <NDescriptionsItem label="状态">{{ statusLabels[detail.status] || detail.status }}</NDescriptionsItem>
          <NDescriptionsItem label="IP">{{ detail.ip }}</NDescriptionsItem>
          <NDescriptionsItem label="时间">{{ detail.created_at }}</NDescriptionsItem>
        </NDescriptions>
        <div class="mt-16px">
          <div class="mb-8px font-medium">反馈内容</div>
          <div class="whitespace-pre-wrap break-words rounded-8px bg-#f7f8fa p-12px text-14px dark:bg-#1f1f23">
            {{ detail?.content || '无内容' }}
          </div>
        </div>
      </NDrawerContent>
    </NDrawer>
  </div>
</template>

<style scoped></style>
