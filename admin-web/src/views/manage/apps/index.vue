<script setup lang="tsx">
import { computed, onActivated, onMounted, ref } from 'vue';
import { useRouter } from 'vue-router';
import { useMediaQuery } from '@vueuse/core';
import { NButton, NDataTable, NImage, NInput, NPagination, NSelect, NSpace, NTag } from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import { fetchGetApps } from '@/service/api';

defineOptions({ name: 'ManageApps' });

const router = useRouter();
const isMobile = useMediaQuery('(max-width: 767px)');

const loading = ref(false);
const items = ref<Api.Apps.Item[]>([]);
const total = ref(0);
const categories = ref<Api.Apps.Category[]>([]);

const page = ref(1);
const pageSize = ref(10);
const keyword = ref('');
const categoryId = ref<number | ''>('');
const isActive = ref<number | ''>('');

const categoryOptions = computed(() => [
  { label: '全部分类', value: '' },
  ...categories.value.map(item => ({ label: item.name, value: item.id }))
]);

const activeOptions = [
  { label: '全部状态', value: '' },
  { label: '已上架', value: 1 },
  { label: '已下架', value: 0 }
];

async function getData() {
  loading.value = true;

  const { data, error } = await fetchGetApps({
    page: page.value,
    pageSize: pageSize.value,
    keyword: keyword.value || undefined,
    category_id: categoryId.value === '' ? undefined : categoryId.value,
    is_active: isActive.value === '' ? undefined : isActive.value
  });

  if (!error && data) {
    items.value = data.items;
    total.value = data.total;
    categories.value = data.categories;
  }

  loading.value = false;
}

function handleSearch() {
  page.value = 1;
  getData();
}

function handleEdit(row: Api.Apps.Item) {
  router.push(`/manage/apps/${row.id}/edit`);
}

const columns: DataTableColumns<Api.Apps.Item> = [
  {
    key: 'icon',
    title: '图标',
    align: 'center',
    width: 70,
    render: row =>
      row.icon ? <NImage src={row.icon} width={40} height={40} objectFit="cover" style="border-radius:6px" /> : null
  },
  { key: 'name', title: '名称', minWidth: 180, ellipsis: { tooltip: true } },
  {
    key: 'category_name',
    title: '分类',
    width: 130,
    render: row => row.category_name || '-'
  },
  { key: 'package_name', title: '包名', minWidth: 190, ellipsis: { tooltip: true } },
  { key: 'version', title: '版本', width: 90 },
  { key: 'download_count', title: '下载数', width: 90, align: 'right' },
  {
    key: 'is_active',
    title: '上架',
    width: 90,
    align: 'center',
    render: row => (
      <NTag type={row.is_active ? 'success' : 'warning'} size="small">
        {row.is_active ? '已上架' : '已下架'}
      </NTag>
    )
  },
  {
    key: 'operate',
    title: '操作',
    width: 90,
    align: 'center',
    render: row => (
      <NButton type="primary" ghost size="small" onClick={() => handleEdit(row)}>
        编辑
      </NButton>
    )
  }
];

onMounted(getData);
// 从编辑页返回时刷新
onActivated(getData);
</script>

<template>
  <div class="p-16px">
    <NCard title="软件列表" :bordered="false" size="small" class="card-wrapper">
      <NSpace class="mb-16px" align="center">
        <NInput
          v-model:value="keyword"
          placeholder="搜索名称或包名"
          clearable
          style="width: 240px"
          @keyup.enter="handleSearch"
          @clear="handleSearch"
        />
        <NSelect
          v-model:value="categoryId"
          :options="categoryOptions"
          placeholder="全部分类"
          style="width: 160px"
          @update:value="handleSearch"
        />
        <NSelect v-model:value="isActive" :options="activeOptions" placeholder="全部状态" style="width: 130px" @update:value="handleSearch" />
        <NButton type="primary" @click="handleSearch">搜索</NButton>
        <NButton @click="getData">刷新</NButton>
      </NSpace>

      <div v-if="isMobile" class="flex flex-col gap-8px">
        <div v-for="row in items" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
          <div class="flex gap-10px">
            <img v-if="row.icon" :src="row.icon" class="size-44px flex-shrink-0 rd-6px object-cover" />
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-6px">
                <span class="truncate font-medium">{{ row.name }}</span>
                <NTag :type="row.is_active ? 'success' : 'warning'" size="tiny">
                  {{ row.is_active ? '已上架' : '已下架' }}
                </NTag>
              </div>
              <div class="mt-4px truncate text-12px op-60">
                {{ row.category_name || '-' }} · v{{ row.version }} · {{ row.download_count }} 次下载
              </div>
            </div>
            <NButton size="small" class="flex-shrink-0" @click="handleEdit(row)">编辑</NButton>
          </div>
        </div>
        <div v-if="!items.length" class="py-24px text-center op-60">无数据</div>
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
          show-quick-jumper
          :prefix="() => `共 ${total} 条`"
          @update:page="getData"
          @update:page-size="handleSearch"
        />
      </div>
    </NCard>
  </div>
</template>

<style scoped></style>
