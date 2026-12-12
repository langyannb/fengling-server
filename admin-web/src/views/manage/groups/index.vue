<script setup lang="tsx">
import { onActivated, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { NButton, NDataTable, NImage, NInput, NPagination, NSpace, NTag } from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import { fetchDeleteGroup, fetchGetGroups } from '@/service/api';
import GroupForm from './modules/group-form.vue';

defineOptions({ name: 'ManageGroups' });

const isMobile = useMediaQuery('(max-width: 767px)');

const loading = ref(false);
const items = ref<Api.Social.Group[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(10);
const keyword = ref('');

const showForm = ref(false);
const editing = ref<Api.Social.Group | null>(null);

async function getData() {
  loading.value = true;

  const { data, error } = await fetchGetGroups({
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

function handleEdit(row: Api.Social.Group) {
  editing.value = row;
  showForm.value = true;
}

function handleDelete(row: Api.Social.Group) {
  window.$dialog?.warning({
    title: '解散群组',
    content: `确定解散「${row.name}」吗？将删除该群和成员关系，聊天记录保留。`,
    positiveText: '解散',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { error, data } = await fetchDeleteGroup(row.id);

      if (error || !data) {
        window.$message?.error('解散失败');
        return;
      }

      window.$message?.success('已解散');
      getData();
    }
  });
}

const columns: DataTableColumns<Api.Social.Group> = [
  {
    key: 'icon',
    title: '头像',
    width: 70,
    align: 'center',
    render: row =>
      row.icon ? <NImage src={row.icon} width={38} height={38} objectFit="cover" style="border-radius:50%" /> : null
  },
  { key: 'name', title: '群名', minWidth: 140, ellipsis: { tooltip: true } },
  { key: 'member_count', title: '成员', width: 80, align: 'right' },
  { key: 'description', title: '简介', minWidth: 160, ellipsis: { tooltip: true }, render: row => row.description || '-' },
  {
    key: 'state',
    title: '状态',
    width: 150,
    align: 'center',
    render: row => (
      <NSpace justify="center" size={4}>
        <NTag type={row.is_active ? 'success' : 'warning'} size="small">
          {row.is_active ? '启用' : '停用'}
        </NTag>
        {row.all_muted ? (
          <NTag type="error" size="small">
            全体禁言
          </NTag>
        ) : null}
      </NSpace>
    )
  },
  { key: 'created_at', title: '创建时间', width: 160, render: row => row.created_at.slice(0, 16) },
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
          解散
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
    <NCard title="群组管理" :bordered="false" size="small">
      <NSpace class="mb-16px" align="center">
        <NInput
          v-model:value="keyword"
          placeholder="搜索群名"
          clearable
          style="width: 220px"
          @keyup.enter="handleSearch"
          @clear="handleSearch"
        />
        <NButton type="primary" @click="handleSearch">搜索</NButton>
      </NSpace>

      <div v-if="isMobile" class="flex flex-col gap-8px">
        <div v-for="row in items" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
          <div class="flex items-center gap-10px">
            <img v-if="row.icon" :src="row.icon" class="size-40px flex-shrink-0 rounded-full object-cover" />
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-6px">
                <span class="truncate font-medium">{{ row.name }}</span>
                <NTag :type="row.is_active ? 'success' : 'warning'" size="tiny">
                  {{ row.is_active ? '启用' : '停用' }}
                </NTag>
              </div>
              <div class="mt-4px text-12px op-60">
                {{ row.member_count ?? 0 }} 成员 · {{ row.created_at.slice(0, 10) }}
              </div>
            </div>
          </div>
          <div class="mt-8px flex justify-end gap-8px">
            <NButton size="tiny" @click="handleEdit(row)">编辑</NButton>
            <NButton size="tiny" type="error" ghost @click="handleDelete(row)">解散</NButton>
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

    <GroupForm v-model:show="showForm" :record="editing" @saved="getData" />
  </div>
</template>

<style scoped></style>
