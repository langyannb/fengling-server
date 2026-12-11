<script setup lang="tsx">
import { computed, onActivated, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { NButton, NDataTable, NImage, NInput, NPagination, NSelect, NSpace, NTag } from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import { fetchDeleteCategory, fetchGetCategories } from '@/service/api';
import CategoryForm from './modules/category-form.vue';

defineOptions({ name: 'ManageCategories' });

const isMobile = useMediaQuery('(max-width: 767px)');

const loading = ref(false);
const items = ref<Api.Content.Category[]>([]);
const parents = ref<Api.Content.CategoryParent[]>([]);
const total = ref(0);

const page = ref(1);
const pageSize = ref(20);
const keyword = ref('');
const isActive = ref<number | ''>('');
const parentId = ref<number | ''>('');

const showForm = ref(false);
const editing = ref<Api.Content.Category | null>(null);

const activeOptions = [
  { label: '全部状态', value: '' },
  { label: '已启用', value: 1 },
  { label: '已停用', value: 0 }
];

const parentOptions = computed(() => [
  { label: '全部父级', value: '' },
  { label: '一级分类', value: 0 },
  ...parents.value.map(item => ({ label: item.name, value: item.id }))
]);

async function getData() {
  loading.value = true;

  const { data, error } = await fetchGetCategories({
    page: page.value,
    pageSize: pageSize.value,
    keyword: keyword.value || undefined,
    is_active: isActive.value === '' ? undefined : isActive.value,
    parent_id: parentId.value === '' ? undefined : parentId.value
  });

  if (!error && data) {
    items.value = data.items;
    total.value = data.total;
    parents.value = data.parents;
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

function handleEdit(row: Api.Content.Category) {
  editing.value = row;
  showForm.value = true;
}

function handleDelete(row: Api.Content.Category) {
  window.$dialog?.warning({
    title: '删除分类',
    content: `确定删除「${row.name}」吗？`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { error } = await fetchDeleteCategory(row.id);

      if (error) {
        window.$message?.error('删除失败');
        return;
      }

      window.$message?.success('已删除');
      getData();
    }
  });
}

const columns: DataTableColumns<Api.Content.Category> = [
  {
    key: 'icon',
    title: '图标',
    align: 'center',
    width: 70,
    render: row =>
      row.icon ? <NImage src={row.icon} width={36} height={36} objectFit="cover" style="border-radius:6px" /> : null
  },
  { key: 'name', title: '名称', minWidth: 150, ellipsis: { tooltip: true } },
  {
    key: 'parent_name',
    title: '父级',
    width: 130,
    render: row => row.parent_name || <span class="op-40">一级</span>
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
    <NCard title="分类管理" :bordered="false" size="small">
      <NSpace class="mb-16px" align="center">
        <NInput
          v-model:value="keyword"
          placeholder="搜索分类名称"
          clearable
          style="width: 200px"
          @keyup.enter="handleSearch"
          @clear="handleSearch"
        />
        <NSelect v-model:value="parentId" :options="parentOptions" style="width: 150px" @update:value="handleSearch" />
        <NSelect v-model:value="isActive" :options="activeOptions" style="width: 130px" @update:value="handleSearch" />
        <NButton type="primary" @click="handleSearch">搜索</NButton>
        <NButton @click="handleCreate">新增分类</NButton>
      </NSpace>

      <div v-if="isMobile" class="flex flex-col gap-8px">
        <div v-for="row in items" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
          <div class="flex items-center gap-10px">
            <img v-if="row.icon" :src="row.icon" class="size-40px flex-shrink-0 rd-6px object-cover" />
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-6px">
                <span class="truncate font-medium">{{ row.name }}</span>
                <NTag :type="row.is_active ? 'success' : 'warning'" size="tiny">
                  {{ row.is_active ? '已启用' : '已停用' }}
                </NTag>
              </div>
              <div class="mt-4px text-12px op-60">
                {{ row.parent_name || '一级分类' }} · 排序 {{ row.sort_order }}
              </div>
            </div>
          </div>
          <div class="mt-8px flex justify-end gap-8px">
            <NButton size="tiny" @click="handleEdit(row)">编辑</NButton>
            <NButton size="tiny" type="error" ghost @click="handleDelete(row)">删除</NButton>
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
          :page-sizes="[20, 50, 100]"
          :prefix="() => `共 ${total} 条`"
          @update:page="getData"
          @update:page-size="handleSearch"
        />
      </div>
    </NCard>

    <CategoryForm v-model:show="showForm" :record="editing" :parents="parents" @saved="getData" />
  </div>
</template>

<style scoped></style>
