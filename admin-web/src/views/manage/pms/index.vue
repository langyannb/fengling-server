<script setup lang="tsx">
import { computed, onActivated, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { NButton, NDataTable, NDrawer, NDrawerContent, NInput, NPagination, NSpace, NSpin } from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import { fetchClearPmConversation, fetchDeletePmMessage, fetchGetPmMessages, fetchGetPms } from '@/service/api';

defineOptions({ name: 'ManagePms' });

const isMobile = useMediaQuery('(max-width: 767px)');
const drawerWidth = computed(() => (isMobile.value ? '100vw' : 620));

const loading = ref(false);
const items = ref<Api.Social.Pm[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(10);
const keyword = ref('');

const showMessages = ref(false);
const active = ref<Api.Social.Pm | null>(null);
const msgLoading = ref(false);
const messages = ref<Api.Social.PmMessage[]>([]);
const msgTotal = ref(0);

function userName(user: Api.Social.PmUser) {
  return user.nickname || user.username || `#${user.id}`;
}

async function getData() {
  loading.value = true;

  const { data, error } = await fetchGetPms({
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

async function openMessages(row: Api.Social.Pm) {
  active.value = row;
  showMessages.value = true;
  messages.value = [];
  msgTotal.value = 0;
  msgLoading.value = true;

  const { data, error } = await fetchGetPmMessages(row.id, { page: 1, pageSize: 100 });

  msgLoading.value = false;

  if (error || !data) {
    window.$message?.error('消息加载失败');
    return;
  }

  messages.value = data.items;
  msgTotal.value = data.total;
}

function clearConversation() {
  if (!active.value) return;

  window.$dialog?.warning({
    title: '清空会话',
    content: `将永久删除该会话全部 ${msgTotal.value} 条消息，会话本身保留为空，此操作不可撤销。`,
    positiveText: '清空',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { data, error } = await fetchClearPmConversation(active.value!.id);

      if (error || !data) {
        window.$message?.error('清空失败');
        return;
      }

      window.$message?.success(`已删除 ${data.deleted} 条消息`);
      showMessages.value = false;
      getData();
    }
  });
}

function deleteMessage(msg: Api.Social.PmMessage) {
  if (!active.value) return;

  window.$dialog?.warning({
    title: '删除私聊消息',
    content: `确定删除这条消息吗？内容：${(msg.content || '[图片]').slice(0, 60)}`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { error } = await fetchDeletePmMessage(active.value!.id, msg.id);

      if (error) {
        window.$message?.error('删除失败');
        return;
      }

      window.$message?.success('已删除');
      openMessages(active.value!);
      getData();
    }
  });
}

const columns: DataTableColumns<Api.Social.Pm> = [
  {
    key: 'pair',
    title: '对话双方',
    minWidth: 200,
    render: row => `${userName(row.user_a)} ↔ ${userName(row.user_b)}`
  },
  { key: 'last_message', title: '最后消息', minWidth: 220, ellipsis: { tooltip: true }, render: row => row.last_message || '-' },
  { key: 'last_at', title: '最后时间', width: 160, render: row => (row.last_at ? row.last_at.slice(0, 16) : '-') },
  {
    key: 'operate',
    title: '操作',
    width: 90,
    align: 'center',
    render: row => (
      <NButton type="primary" ghost size="small" onClick={() => openMessages(row)}>
        查看
      </NButton>
    )
  }
];

onMounted(getData);
onActivated(getData);
</script>

<template>
  <div class="p-16px">
    <NCard title="私聊管理" :bordered="false" size="small">
      <NSpace class="mb-16px" align="center">
        <NInput
          v-model:value="keyword"
          placeholder="搜索用户名/昵称"
          clearable
          style="width: 240px"
          @keyup.enter="handleSearch"
          @clear="handleSearch"
        />
        <NButton type="primary" @click="handleSearch">搜索</NButton>
      </NSpace>

      <div v-if="isMobile" class="flex flex-col gap-8px">
        <div v-for="row in items" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
          <div class="flex items-center justify-between gap-8px">
            <div class="min-w-0 flex-1">
              <div class="truncate font-medium">{{ userName(row.user_a) }} ↔ {{ userName(row.user_b) }}</div>
              <div class="mt-4px truncate text-12px">{{ row.last_message || '无消息' }}</div>
              <div class="mt-4px text-12px op-60">{{ row.last_at ? row.last_at.slice(0, 16) : '-' }}</div>
            </div>
            <NButton size="tiny" class="flex-shrink-0" @click="openMessages(row)">查看</NButton>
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

    <NDrawer v-model:show="showMessages" :width="drawerWidth">
      <NDrawerContent
        :title="active ? `${userName(active.user_a)} ↔ ${userName(active.user_b)}` : '聊天记录'"
        closable
      >
        <div class="mb-12px flex items-center justify-between gap-8px">
          <span class="text-12px op-60">共 {{ msgTotal }} 条，显示最近 {{ messages.length }} 条</span>
          <NButton size="small" type="error" ghost @click="clearConversation">清空会话</NButton>
        </div>
        <NSpin :show="msgLoading">
          <div class="flex flex-col gap-10px">
            <div v-for="msg in messages" :key="msg.id" class="rounded-8px bg-#f7f8fa p-10px dark:bg-#1f1f23">
              <div class="flex items-center justify-between gap-8px text-12px op-60">
                <span>{{ msg.nickname || msg.username || `#${msg.from_user}` }}</span>
                <span class="flex items-center gap-8px">
                  {{ msg.created_at.slice(0, 16) }}
                  <NButton size="tiny" type="error" ghost @click="deleteMessage(msg)">删除</NButton>
                </span>
              </div>
              <div class="mt-4px whitespace-pre-wrap break-words text-14px">
                {{ msg.content || (msg.image ? '[图片]' : '[无内容]') }}
              </div>
            </div>
            <div v-if="!messages.length" class="py-24px text-center op-60">暂无消息</div>
          </div>
        </NSpin>
      </NDrawerContent>
    </NDrawer>
  </div>
</template>

<style scoped></style>
