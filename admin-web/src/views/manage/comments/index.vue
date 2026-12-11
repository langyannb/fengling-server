<script setup lang="tsx">
import { computed, onActivated, onMounted, ref } from 'vue';
import { NButton, NDataTable, NInput, NPagination, NSelect, NSpace, NTag } from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import { fetchDeleteComment, fetchGetApps, fetchGetComments } from '@/service/api';

defineOptions({ name: 'ManageComments' });

const loading = ref(false);
const items = ref<Api.Misc.Comment[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(10);
const keyword = ref('');
const appId = ref<number | null>(null);

const appOptions = ref<{ label: string; value: number }[]>([]);

const selectedAppName = computed(() => appOptions.value.find(item => item.value === appId.value)?.label || '');

async function loadApps() {
  const { data } = await fetchGetApps({ page: 1, pageSize: 100 });
  if (data) appOptions.value = data.items.map(item => ({ label: item.name, value: item.id }));
}

async function getData() {
  loading.value = true;

  const { data, error } = await fetchGetComments({
    page: page.value,
    pageSize: pageSize.value,
    keyword: keyword.value || undefined,
    app_id: appId.value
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

function userName(row: Api.Misc.Comment) {
  return row.nickname || row.username || `#${row.user_id}`;
}

function ratingText(row: Api.Misc.Comment) {
  return row.rating === null ? '未评分' : `${row.rating} 星`;
}

function handleDelete(row: Api.Misc.Comment) {
  window.$dialog?.warning({
    title: '删除评论',
    content: `确定删除「${userName(row)}」在「${row.app_name || row.app_id}」下的评论吗？`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { error, data } = await fetchDeleteComment(row.id);

      if (error || !data) {
        window.$message?.error('删除失败');
        return;
      }

      window.$message?.success('已删除');
      getData();
    }
  });
}

const columns: DataTableColumns<Api.Misc.Comment> = [
  { key: 'app_name', title: '软件', minWidth: 150, ellipsis: { tooltip: true }, render: row => row.app_name || `#${row.app_id}` },
  { key: 'user', title: '用户', width: 130, render: row => userName(row) },
  {
    key: 'rating',
    title: '评分',
    width: 90,
    align: 'center',
    render: row =>
      row.rating === null ? (
        <span class="op-40">未评分</span>
      ) : (
        <NTag type={row.rating >= 4 ? 'success' : row.rating >= 3 ? 'warning' : 'error'} size="small">
          {row.rating} 星
        </NTag>
      )
  },
  { key: 'content', title: '内容', minWidth: 260, ellipsis: { tooltip: true } },
  { key: 'created_at', title: '时间', width: 160, render: row => row.created_at.slice(0, 16) },
  {
    key: 'operate',
    title: '操作',
    width: 90,
    align: 'center',
    render: row => (
      <NButton type="error" ghost size="small" onClick={() => handleDelete(row)}>
        删除
      </NButton>
    )
  }
];

onMounted(async () => {
  loadApps();
  getData();
});
onActivated(getData);
</script>

<template>
  <div class="p-16px">
    <NCard title="评论管理" :bordered="false" size="small">
      <NSpace class="mb-16px" align="center">
        <NInput
          v-model:value="keyword"
          placeholder="搜索内容/软件/用户"
          clearable
          style="width: 240px"
          @keyup.enter="handleSearch"
          @clear="handleSearch"
        />
        <NSelect
          v-model:value="appId"
          :options="appOptions"
          filterable
          clearable
          placeholder="全部软件"
          style="width: 200px"
          @update:value="handleSearch"
        />
        <NButton type="primary" @click="handleSearch">搜索</NButton>
      </NSpace>

      <div class="flex flex-col gap-8px md:hidden">
        <div v-for="row in items" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
          <div class="flex items-center justify-between gap-8px">
            <span class="truncate font-medium">{{ row.app_name || `#${row.app_id}` }}</span>
            <NTag size="tiny">{{ ratingText(row) }}</NTag>
          </div>
          <div class="mt-4px line-clamp-3 text-14px">{{ row.content }}</div>
          <div class="mt-6px flex items-center justify-between gap-8px text-12px op-60">
            <span class="truncate">{{ userName(row) }} · {{ row.created_at.slice(0, 16) }}</span>
            <NButton size="tiny" type="error" ghost class="flex-shrink-0" @click="handleDelete(row)">删除</NButton>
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

      <div class="mt-16px flex flex-wrap items-center justify-between gap-8px">
        <span v-if="selectedAppName" class="text-12px op-60">当前筛选：{{ selectedAppName }}</span>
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
