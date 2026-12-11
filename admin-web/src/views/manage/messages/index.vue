<script setup lang="tsx">
import { computed, onActivated, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { NButton, NDataTable, NInput, NPagination, NSelect, NSpace, NTag } from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import { fetchClearGroupMessages, fetchDeleteGroupMessage, fetchGetGroupMessages } from '@/service/api';

defineOptions({ name: 'ManageGroupMessages' });

const isMobile = useMediaQuery('(max-width: 767px)');

const loading = ref(false);
const items = ref<Api.Social.Message[]>([]);
const groups = ref<{ id: number; name: string }[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(20);
const keyword = ref('');
const groupId = ref<number | ''>('');

const groupOptions = computed(() => [
  { label: '全部群组', value: '' },
  ...groups.value.map(item => ({ label: item.name, value: item.id }))
]);

const groupNames = computed(() => new Map(groups.value.map(item => [item.id, item.name])));

function senderName(row: Api.Social.Message) {
  return row.nickname || row.username || `#${row.user_id}`;
}

function preview(row: Api.Social.Message) {
  if (row.content) return row.content;
  if (row.image) return '[图片]';
  return '[无内容]';
}

async function getData() {
  loading.value = true;

  const { data, error } = await fetchGetGroupMessages({
    page: page.value,
    pageSize: pageSize.value,
    keyword: keyword.value || undefined,
    group_id: groupId.value === '' ? undefined : groupId.value
  });

  if (!error && data) {
    items.value = data.items;
    total.value = data.total;
    groups.value = data.groups;
  } else {
    window.$message?.error('加载失败');
  }

  loading.value = false;
}

function handleSearch() {
  page.value = 1;
  getData();
}

function handleDelete(row: Api.Social.Message) {
  window.$dialog?.warning({
    title: '删除消息',
    content: `确定删除这条消息吗？内容：${preview(row).slice(0, 60)}`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { error, data } = await fetchDeleteGroupMessage(row.id);

      if (error || !data) {
        window.$message?.error('删除失败');
        return;
      }

      window.$message?.success('已删除');
      getData();
    }
  });
}

function handleClear() {
  if (groupId.value === '') {
    window.$message?.warning('请先选择要清空的群组');
    return;
  }

  const groupName = groupNames.value.get(Number(groupId.value)) || `#${groupId.value}`;

  window.$dialog?.warning({
    title: '清空群消息',
    content: `将删除「${groupName}」当前筛选下的 ${total.value} 条消息，此操作不可撤销。`,
    positiveText: '清空',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { data, error } = await fetchClearGroupMessages(
        Number(groupId.value),
        keyword.value || undefined
      );

      if (error || !data) {
        window.$message?.error('清空失败');
        return;
      }

      window.$message?.success(`已删除 ${data.deleted} 条消息`);
      getData();
    }
  });
}

const columns: DataTableColumns<Api.Social.Message> = [
  { key: 'group', title: '群组', width: 120, render: row => groupNames.value.get(row.group_id) || row.group_id },
  { key: 'sender', title: '发送者', width: 130, render: row => senderName(row) },
  { key: 'content', title: '内容', minWidth: 260, ellipsis: { tooltip: true }, render: row => preview(row) },
  {
    key: 'type',
    title: '类型',
    width: 90,
    align: 'center',
    render: row => (row.is_recalled ? <NTag type="warning" size="small">已撤回</NTag> : <NTag size="small">正常</NTag>)
  },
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

onMounted(getData);
onActivated(getData);
</script>

<template>
  <div class="p-16px">
    <NCard title="群消息" :bordered="false" size="small">
      <NSpace class="mb-16px" align="center">
        <NInput
          v-model:value="keyword"
          placeholder="搜索消息内容"
          clearable
          style="width: 220px"
          @keyup.enter="handleSearch"
          @clear="handleSearch"
        />
        <NSelect v-model:value="groupId" :options="groupOptions" style="width: 160px" @update:value="handleSearch" />
        <NButton type="primary" @click="handleSearch">搜索</NButton>
        <NButton type="error" ghost :disabled="groupId === ''" @click="handleClear">清空该群消息</NButton>
      </NSpace>

      <div v-if="isMobile" class="flex flex-col gap-8px">
        <div v-for="row in items" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
          <div class="flex items-center justify-between gap-8px">
            <div class="min-w-0 flex-1">
              <div class="flex items-center gap-6px">
                <span class="truncate font-medium">{{ senderName(row) }}</span>
                <NTag size="tiny">{{ groupNames.get(row.group_id) || row.group_id }}</NTag>
              </div>
              <div class="mt-4px line-clamp-2 text-12px">{{ preview(row) }}</div>
              <div class="mt-4px text-12px op-60">{{ row.created_at.slice(0, 16) }}</div>
            </div>
            <NButton size="tiny" type="error" ghost class="flex-shrink-0" @click="handleDelete(row)">删除</NButton>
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
          show-size-picker
          :prefix="() => `共 ${total} 条`"
          @update:page="getData"
          @update:page-size="handleSearch"
        />
      </div>
    </NCard>
  </div>
</template>

<style scoped></style>
