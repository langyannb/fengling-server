<script setup lang="tsx">
import { computed, onActivated, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { NButton, NDataTable, NInput, NPagination, NSelect, NSpace, NTag } from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import { fetchDeleteNotification, fetchGetNotifications } from '@/service/api';
import NotificationForm from './modules/notification-form.vue';

defineOptions({ name: 'ManageNotifications' });

const isMobile = useMediaQuery('(max-width: 767px)');

const loading = ref(false);
const items = ref<Api.Social.Notification[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(10);
const keyword = ref('');
const type = ref('');

const showForm = ref(false);

const typeOptions = [
  { label: '全部类型', value: '' },
  { label: '系统消息', value: 'system' },
  { label: '活动通知', value: 'activity' },
  { label: '版本更新', value: 'update' }
];

const typeLabels = computed(() => new Map(typeOptions.map(item => [item.value, item.label])));

function targetName(row: Api.Social.Notification) {
  return row.nickname || row.username || `#${row.user_id}`;
}

async function getData() {
  loading.value = true;

  const { data, error } = await fetchGetNotifications({
    page: page.value,
    pageSize: pageSize.value,
    keyword: keyword.value || undefined,
    type: type.value || undefined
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

function handleDelete(row: Api.Social.Notification) {
  window.$dialog?.warning({
    title: '删除通知',
    content: `确定删除「${row.title}」吗？`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { error, data } = await fetchDeleteNotification(row.id);

      if (error || !data) {
        window.$message?.error('删除失败');
        return;
      }

      window.$message?.success('已删除');
      getData();
    }
  });
}

const columns: DataTableColumns<Api.Social.Notification> = [
  { key: 'title', title: '标题', minWidth: 160, ellipsis: { tooltip: true } },
  {
    key: 'type',
    title: '类型',
    width: 100,
    render: row => typeLabels.value.get(row.type) || row.type
  },
  { key: 'target', title: '目标', width: 130, render: row => targetName(row) },
  { key: 'link', title: '跳转', minWidth: 150, ellipsis: { tooltip: true }, render: row => row.link || '-' },
  {
    key: 'is_read',
    title: '状态',
    width: 90,
    align: 'center',
    render: row => (
      <NTag type={row.is_read ? 'success' : 'default'} size="small">
        {row.is_read ? '已读' : '未读'}
      </NTag>
    )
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
    <NCard title="通知下发" :bordered="false" size="small">
      <NSpace class="mb-16px" align="center">
        <NInput
          v-model:value="keyword"
          placeholder="搜索标题或内容"
          clearable
          style="width: 220px"
          @keyup.enter="handleSearch"
          @clear="handleSearch"
        />
        <NSelect v-model:value="type" :options="typeOptions" style="width: 140px" @update:value="handleSearch" />
        <NButton type="primary" @click="handleSearch">搜索</NButton>
        <NButton @click="showForm = true">新建通知</NButton>
      </NSpace>

      <div v-if="isMobile" class="flex flex-col gap-8px">
        <div v-for="row in items" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
          <div class="flex items-center gap-6px">
            <span class="truncate font-medium">{{ row.title }}</span>
            <NTag :type="row.is_read ? 'success' : 'default'" size="tiny">{{ row.is_read ? '已读' : '未读' }}</NTag>
          </div>
          <div class="mt-4px text-12px op-60">
            {{ typeLabels.get(row.type) || row.type }} · {{ targetName(row) }} · {{ row.created_at.slice(0, 16) }}
          </div>
          <div class="mt-4px line-clamp-2 text-12px">{{ row.content }}</div>
          <div v-if="row.link" class="mt-4px truncate text-12px op-60">跳转：{{ row.link }}</div>
          <div class="mt-8px flex justify-end">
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
          :page-sizes="[10, 20, 50]"
          :prefix="() => `共 ${total} 条`"
          @update:page="getData"
          @update:page-size="handleSearch"
        />
      </div>
    </NCard>

    <NotificationForm v-model:show="showForm" @saved="getData" />
  </div>
</template>

<style scoped></style>
