<script setup lang="tsx">
import { onActivated, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { NButton, NDataTable, NImage, NInput, NPagination, NSelect, NSpace, NTag } from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import { fetchDeleteBanner, fetchGetBanners } from '@/service/api';
import BannerForm from './modules/banner-form.vue';

defineOptions({ name: 'ManageBanners' });

const isMobile = useMediaQuery('(max-width: 767px)');

const loading = ref(false);
const items = ref<Api.Content.Banner[]>([]);
const total = ref(0);

const page = ref(1);
const pageSize = ref(10);
const keyword = ref('');
const isActive = ref<number | ''>('');

const showForm = ref(false);
const editing = ref<Api.Content.Banner | null>(null);

const activeOptions = [
  { label: '全部状态', value: '' },
  { label: '已启用', value: 1 },
  { label: '已停用', value: 0 }
];

async function getData() {
  loading.value = true;

  const { data, error } = await fetchGetBanners({
    page: page.value,
    pageSize: pageSize.value,
    keyword: keyword.value || undefined,
    is_active: isActive.value === '' ? undefined : isActive.value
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

function handleCreate() {
  editing.value = null;
  showForm.value = true;
}

function handleEdit(row: Api.Content.Banner) {
  editing.value = row;
  showForm.value = true;
}

function handleDelete(row: Api.Content.Banner) {
  window.$dialog?.warning({
    title: '删除轮播图',
    content: `确定删除「${row.title || '未命名'}」吗？`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { error } = await fetchDeleteBanner(row.id);

      if (error) {
        window.$message?.error('删除失败');
        return;
      }

      window.$message?.success('已删除');
      getData();
    }
  });
}

const columns: DataTableColumns<Api.Content.Banner> = [
  {
    key: 'image',
    title: '图片',
    width: 140,
    render: row => <NImage src={row.image} width={110} height={52} objectFit="cover" style="border-radius:6px" />
  },
  { key: 'title', title: '标题', minWidth: 140, ellipsis: { tooltip: true } },
  {
    key: 'url',
    title: '链接',
    minWidth: 180,
    ellipsis: { tooltip: true },
    render: row => row.url || '-'
  },
  { key: 'sort_order', title: '排序', width: 80, align: 'right' },
  {
    key: 'is_active',
    title: '启用',
    width: 90,
    align: 'center',
    render: row => (
      <NTag type={row.is_active ? 'success' : 'warning'} size="small">
        {row.is_active ? '已启用' : '已停用'}
      </NTag>
    )
  },
  {
    key: 'operate',
    title: '操作',
    width: 130,
    align: 'center',
    render: row => (
      <NSpace justify="center" size={8}>
        <NButton type="primary" ghost size="small" onClick={() => handleEdit(row)}>
          编辑
        </NButton>
        <NButton type="error" ghost size="small" onClick={() => handleDelete(row)}>
          删除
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
    <NCard title="轮播图" :bordered="false" size="small">
      <NSpace class="mb-16px" align="center">
        <NInput
          v-model:value="keyword"
          placeholder="搜索标题"
          clearable
          style="width: 200px"
          @keyup.enter="handleSearch"
          @clear="handleSearch"
        />
        <NSelect v-model:value="isActive" :options="activeOptions" style="width: 130px" @update:value="handleSearch" />
        <NButton type="primary" @click="handleSearch">搜索</NButton>
        <NButton @click="handleCreate">新增轮播</NButton>
      </NSpace>

      <div v-if="isMobile" class="flex flex-col gap-8px">
        <div v-for="row in items" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
          <img :src="row.image" class="mb-8px h-90px w-full rd-6px object-cover" />
          <div class="flex items-center justify-between gap-8px">
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-6px">
                <span class="truncate font-medium">{{ row.title || '未命名' }}</span>
                <NTag :type="row.is_active ? 'success' : 'warning'" size="tiny">
                  {{ row.is_active ? '已启用' : '已停用' }}
                </NTag>
              </div>
              <div class="mt-4px truncate text-12px op-60">{{ row.url || '无链接' }} · 排序 {{ row.sort_order }}</div>
            </div>
            <NSpace :size="6">
              <NButton size="tiny" @click="handleEdit(row)">编辑</NButton>
              <NButton size="tiny" type="error" ghost @click="handleDelete(row)">删除</NButton>
            </NSpace>
          </div>
        </div>
        <div v-if="!items.length" class="py-24px text-center op-60">暂无数据</div>
      </div>

      <NDataTable
        v-else
        :columns="columns"
        :data="items"
        :loading="loading"
        :row-key="row => row.id"
        :bordered="false"
        size="small"
      />

      <div class="mt-16px flex justify-end">
        <NPagination
          v-model:page="page"
          v-model:page-size="pageSize"
          :item-count="total"
          :page-sizes="[10, 20, 50]"
          show-size-picker
          :prefix="() => `共 ${total} 条`"
          @update:page="getData"
          @update:page-size="handleSearch"
        />
      </div>
    </NCard>

    <BannerForm v-model:show="showForm" :record="editing" @saved="getData" />
  </div>
</template>

<style scoped></style>
