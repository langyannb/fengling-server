<script setup lang="tsx">
import { onActivated, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { NButton, NDataTable, NInput, NPagination, NSelect, NSpace, NTag } from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import { fetchCloseOrder, fetchFulfillOrder, fetchGetOrders } from '@/service/api';

defineOptions({ name: 'ManageOrders' });

const isMobile = useMediaQuery('(max-width: 767px)');
const loading = ref(false);
const items = ref<Api.Shop.Order[]>([]);
const total = ref(0);
const page = ref(1);
const pageSize = ref(20);
const status = ref('');
const keyword = ref('');

const statusOptions = [
  { label: '全部状态', value: '' },
  { label: '待支付', value: 'pending' },
  { label: '已支付', value: 'paid' },
  { label: '失败', value: 'failed' },
  { label: '已关闭', value: 'closed' }
];

const statusLabel: Record<string, string> = {
  pending: '待支付',
  paid: '已支付',
  failed: '失败',
  closed: '已关闭'
};

const statusType: Record<string, 'default' | 'success' | 'warning' | 'error'> = {
  pending: 'warning',
  paid: 'success',
  failed: 'error',
  closed: 'default'
};

async function getData() {
  loading.value = true;
  const { data, error } = await fetchGetOrders({
    page: page.value,
    pageSize: pageSize.value,
    status: status.value || undefined,
    keyword: keyword.value || undefined
  });
  loading.value = false;

  if (error || !data) {
    window.$message?.error('订单加载失败');
    return;
  }

  items.value = data.items;
  total.value = data.total;
}

function search() {
  page.value = 1;
  getData();
}

function fulfill(row: Api.Shop.Order) {
  window.$dialog?.warning({
    title: '手动补单',
    content: `确认将订单 ${row.order_no} 标记为已支付，并给「${row.user_name}」加 ${row.points} 积分？此操作会写积分日志。`,
    positiveText: '补单',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { error } = await fetchFulfillOrder(row.order_no);

      if (error) {
        window.$message?.error('补单失败');
        return;
      }

      window.$message?.success('补单成功');
      getData();
    }
  });
}

function close(row: Api.Shop.Order) {
  window.$dialog?.warning({
    title: '关闭订单',
    content: `确认关闭订单 ${row.order_no}？关闭后不能再补单。`,
    positiveText: '关闭',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { error } = await fetchCloseOrder(row.order_no);

      if (error) {
        window.$message?.error('关闭失败');
        return;
      }

      window.$message?.success('已关闭');
      getData();
    }
  });
}

const columns: DataTableColumns<Api.Shop.Order> = [
  { key: 'order_no', title: '订单号', minWidth: 190, ellipsis: { tooltip: true } },
  { key: 'user', title: '用户', width: 130, render: row => row.user_name || row.username },
  { key: 'product_name', title: '商品', width: 130 },
  { key: 'points', title: '积分', width: 80, align: 'right' },
  { key: 'money', title: '金额', width: 90, align: 'right', render: row => `¥${row.money}` },
  { key: 'pay_type', title: '支付', width: 80, render: row => (row.pay_type === 'wxpay' ? '微信' : '支付宝') },
  {
    key: 'status',
    title: '状态',
    width: 100,
    align: 'center',
    render: row => (
      <NTag type={statusType[row.status]} size="small">
        {statusLabel[row.status] || row.status}
      </NTag>
    )
  },
  { key: 'created_at', title: '创建时间', width: 160, render: row => row.created_at.slice(0, 16) },
  {
    key: 'operate',
    title: '操作',
    width: 150,
    align: 'center',
    render: row =>
      row.status === 'pending' ? (
        <NSpace justify="center" size="small">
          <NButton size="small" type="primary" ghost onClick={() => fulfill(row)}>
            补单
          </NButton>
          <NButton size="small" type="error" ghost onClick={() => close(row)}>
            关闭
          </NButton>
        </NSpace>
      ) : null
  }
];

onMounted(getData);
onActivated(getData);
</script>

<template>
  <div class="p-16px">
    <NCard title="订单管理" :bordered="false" size="small">
      <NSpace class="mb-16px" align="center">
        <NSelect v-model:value="status" :options="statusOptions" style="width: 130px" @update:value="search" />
        <NInput
          v-model:value="keyword"
          placeholder="订单号 / 交易号 / 用户名"
          clearable
          style="width: 240px"
          @keyup.enter="search"
          @clear="search"
        />
        <NButton type="primary" @click="search">筛选</NButton>
        <NButton @click="getData">刷新</NButton>
      </NSpace>

      <div class="flex flex-col gap-8px md:hidden">
        <div v-for="row in items" :key="row.order_no" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
          <div class="flex items-center justify-between gap-8px">
            <span class="truncate font-mono text-12px">{{ row.order_no }}</span>
            <NTag :type="statusType[row.status]" size="tiny">{{ statusLabel[row.status] || row.status }}</NTag>
          </div>
          <div class="mt-4px text-12px">
            {{ row.user_name || row.username }} · {{ row.product_name }} · {{ row.points }} 积分 · ¥{{ row.money }}
          </div>
          <div class="mt-2px text-12px op-60">
            {{ row.pay_type === 'wxpay' ? '微信' : '支付宝' }} · {{ row.created_at.slice(0, 16) }}
          </div>
          <div v-if="row.status === 'pending'" class="mt-8px flex justify-end gap-8px">
            <NButton size="tiny" type="primary" ghost @click="fulfill(row)">补单</NButton>
            <NButton size="tiny" type="error" ghost @click="close(row)">关闭</NButton>
          </div>
        </div>
        <div v-if="!items.length" class="py-24px text-center op-60">暂无订单</div>
      </div>

      <div class="hidden md:block">
        <NDataTable
          :columns="columns"
          :data="items"
          :loading="loading"
          :row-key="row => row.order_no"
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
