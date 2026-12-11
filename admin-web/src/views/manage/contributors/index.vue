<script setup lang="tsx">
import { onActivated, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { NButton, NDataTable, NImage, NInput, NPagination, NSpace } from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import { fetchDeleteContributor, fetchGetContributors } from '@/service/api';
import ContributorForm from './modules/contributor-form.vue';

defineOptions({ name: 'ManageContributors' });

const isMobile = useMediaQuery('(max-width: 767px)');

const loading = ref(false);
const items = ref<Api.Contributor.Item[]>([]);
const total = ref(0);

const page = ref(1);
const pageSize = ref(10);
const keyword = ref('');

const showForm = ref(false);
const editing = ref<Api.Contributor.Item | null>(null);

async function getData() {
  loading.value = true;

  const { data, error } = await fetchGetContributors({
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

function handleCreate() {
  editing.value = null;
  showForm.value = true;
}

function handleEdit(row: Api.Contributor.Item) {
  editing.value = row;
  showForm.value = true;
}

function handleDelete(row: Api.Contributor.Item) {
  window.$dialog?.warning({
    title: '删除投稿人',
    content: `确定删除「${row.name || row.qq}」吗？`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { error } = await fetchDeleteContributor(row.id);

      if (error) {
        window.$message?.error('删除失败');
        return;
      }

      window.$message?.success('已删除');
      getData();
    }
  });
}

const columns: DataTableColumns<Api.Contributor.Item> = [
  {
    key: 'avatar',
    title: '头像',
    width: 70,
    align: 'center',
    render: row =>
      row.avatar ? (
        <NImage src={row.avatar} width={36} height={36} objectFit="cover" style="border-radius:50%" />
      ) : null
  },
  { key: 'name', title: '昵称', minWidth: 120, render: row => row.name || '-' },
  { key: 'qq', title: 'QQ', width: 130 },
  { key: 'app_count', title: '贡献数', width: 90, align: 'right' },
  { key: 'sort_order', title: '排序', width: 80, align: 'right' },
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
    <NCard title="投稿人" :bordered="false" size="small">
      <NSpace class="mb-16px" align="center">
        <NInput
          v-model:value="keyword"
          placeholder="搜索昵称或 QQ"
          clearable
          style="width: 220px"
          @keyup.enter="handleSearch"
          @clear="handleSearch"
        />
        <NButton type="primary" @click="handleSearch">搜索</NButton>
        <NButton @click="handleCreate">新增投稿人</NButton>
      </NSpace>

      <div v-if="isMobile" class="flex flex-col gap-8px">
        <div v-for="row in items" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
          <div class="flex items-center gap-10px">
            <img v-if="row.avatar" :src="row.avatar" class="size-40px flex-shrink-0 rounded-full object-cover" />
            <div class="min-w-0 flex-1">
              <div class="truncate font-medium">{{ row.name || row.qq }}</div>
              <div class="mt-4px text-12px op-60">QQ {{ row.qq }} · 贡献 {{ row.app_count }}</div>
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
          :prefix="() => `共 ${total} 条`"
          @update:page="getData"
          @update:page-size="handleSearch"
        />
      </div>
    </NCard>

    <ContributorForm v-model:show="showForm" :record="editing" @saved="getData" />
  </div>
</template>

<style scoped></style>
