<script setup lang="tsx">
import { onActivated, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { NButton, NDataTable, NInput, NPagination, NSpace, NTag } from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import { fetchGetInvites } from '@/service/api';

defineOptions({ name: 'ManageInvites' });

const isMobile = useMediaQuery('(max-width: 767px)');
const loading = ref(false);
const items = ref<Api.Invite.Record[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(20);
const keyword = ref('');

async function getData() {
  loading.value = true;
  const { data, error } = await fetchGetInvites({
    page: page.value,
    pageSize: pageSize.value,
    keyword: keyword.value || undefined
  });
  loading.value = false;

  if (error || !data) {
    window.$message?.error('邀请记录加载失败');
    return;
  }

  items.value = data.items;
  total.value = data.total;
}

function search() {
  page.value = 1;
  getData();
}

const columns: DataTableColumns<Api.Invite.Record> = [
  { key: 'inviter', title: '邀请人', minWidth: 140, render: row => row.inviter_name },
  { key: 'invitee', title: '被邀请人', minWidth: 140, render: row => row.invitee_name },
  { key: 'code', title: '邀请码', width: 110 },
  { key: 'inviter_points', title: '邀请人积分', width: 110, align: 'right' },
  { key: 'invitee_points', title: '被邀请人积分', width: 120, align: 'right' },
  { key: 'created_at', title: '时间', width: 160, render: row => row.created_at.slice(0, 16) }
];

onMounted(getData);
onActivated(getData);
</script>

<template>
  <div class="p-16px">
    <NCard title="邀请记录" :bordered="false" size="small">
      <NSpace class="mb-16px" align="center">
        <NInput
          v-model:value="keyword"
          placeholder="邀请人 / 被邀请人 用户名或昵称"
          clearable
          style="width: 280px"
          @keyup.enter="search"
          @clear="search"
        />
        <NButton type="primary" @click="search">搜索</NButton>
        <NButton @click="getData">刷新</NButton>
      </NSpace>

      <div class="flex flex-col gap-8px md:hidden">
        <div v-for="row in items" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
          <div class="flex items-center justify-between gap-8px">
            <div class="min-w-0">
              <div class="truncate font-medium">{{ row.inviter_name }} → {{ row.invitee_name }}</div>
              <div class="mt-2px text-12px op-60">邀请码 {{ row.code }} · {{ row.created_at.slice(0, 16) }}</div>
            </div>
            <NTag size="tiny">+{{ row.inviter_points }}/+{{ row.invitee_points }}</NTag>
          </div>
          <div class="mt-4px text-12px op-60">双方获得积分</div>
        </div>
        <div v-if="!items.length" class="py-24px text-center op-60">暂无记录</div>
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
          :page-sizes="[20, 50, 100]"
          :prefix="() => `共 ${total} 条`"
          @update:page="getData"
          @update:page-size="search"
        />
      </div>
    </NCard>
  </div>
</template>

<style scoped></style>
