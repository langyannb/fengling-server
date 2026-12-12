<script setup lang="tsx">
import { computed, onActivated, onMounted, ref } from 'vue';
import { NButton, NDataTable, NDrawer, NDrawerContent, NInput, NPagination, NSpace } from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import { useMediaQuery } from '@vueuse/core';
import { fetchGetCrashReport, fetchGetCrashReports } from '@/service/api';

defineOptions({ name: 'ManageCrashReports' });

const isMobile = useMediaQuery('(max-width: 767px)');
const drawerWidth = computed(() => (isMobile.value ? '100vw' : 640));

const loading = ref(false);
const items = ref<Api.Misc.CrashReport[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(10);
const keyword = ref('');

const showDetail = ref(false);
const detail = ref<Api.Misc.CrashReport | null>(null);
const detailLoading = ref(false);

async function getData() {
  loading.value = true;

  const { data, error } = await fetchGetCrashReports({
    page: page.value,
    pageSize: pageSize.value,
    keyword: keyword.value || undefined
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

async function openDetail(row: Api.Misc.CrashReport) {
  showDetail.value = true;
  detail.value = row;
  detailLoading.value = true;

  const { data, error } = await fetchGetCrashReport(row.id);
  detailLoading.value = false;

  if (!error && data) detail.value = data;
  else window.$message?.error('详情加载失败');
}

const columns: DataTableColumns<Api.Misc.CrashReport> = [
  { key: 'device', title: '设备', minWidth: 150, ellipsis: { tooltip: true } },
  { key: 'android_version', title: '安卓版本', width: 110 },
  { key: 'app_version', title: 'App 版本', width: 160, ellipsis: { tooltip: true } },
  { key: 'ip', title: 'IP', width: 130 },
  { key: 'created_at', title: '时间', width: 160, render: row => row.created_at.slice(0, 16) },
  {
    key: 'operate',
    title: '操作',
    width: 90,
    align: 'center',
    render: row => (
      <NButton type="primary" ghost size="small" onClick={() => openDetail(row)}>
        详情
      </NButton>
    )
  }
];

onMounted(getData);
onActivated(getData);
</script>

<template>
  <div class="p-16px">
    <NCard title="崩溃日志" :bordered="false" size="small">
      <NSpace class="mb-16px" align="center">
        <NInput
          v-model:value="keyword"
          placeholder="搜索设备/版本"
          clearable
          style="width: 240px"
          @keyup.enter="handleSearch"
          @clear="handleSearch"
        />
        <NButton type="primary" @click="handleSearch">搜索</NButton>
      </NSpace>

      <div class="flex flex-col gap-8px md:hidden">
        <div v-for="row in items" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
          <div class="flex items-center justify-between gap-8px">
            <span class="truncate font-medium">{{ row.device }}</span>
            <NButton size="tiny" @click="openDetail(row)">详情</NButton>
          </div>
          <div class="mt-4px text-12px op-60">
            Android {{ row.android_version }} · App {{ row.app_version }} · {{ row.created_at.slice(0, 16) }}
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
      <NDrawerContent title="崩溃详情" closable>
        <NSpin :show="detailLoading">
          <NDescriptions v-if="detail" :column="1" label-placement="left" bordered size="small">
            <NDescriptionsItem label="设备">{{ detail.device }}</NDescriptionsItem>
            <NDescriptionsItem label="安卓版本">{{ detail.android_version }}</NDescriptionsItem>
            <NDescriptionsItem label="App 版本">{{ detail.app_version }}</NDescriptionsItem>
            <NDescriptionsItem label="IP">{{ detail.ip }}</NDescriptionsItem>
            <NDescriptionsItem label="时间">{{ detail.created_at }}</NDescriptionsItem>
          </NDescriptions>
          <div class="mt-16px">
            <div class="mb-8px font-medium">堆栈</div>
            <pre class="max-h-60vh overflow-auto whitespace-pre-wrap break-all rounded-8px bg-#f7f8fa p-12px text-12px dark:bg-#1f1f23">{{ detail?.stack || '无堆栈信息' }}</pre>
          </div>
        </NSpin>
      </NDrawerContent>
    </NDrawer>
  </div>
</template>

<style scoped></style>
