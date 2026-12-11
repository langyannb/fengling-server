<script setup lang="tsx">
import { computed, onActivated, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import {
  NButton,
  NDataTable,
  NForm,
  NFormItem,
  NGrid,
  NGridItem,
  NInput,
  NInputNumber,
  NModal,
  NSelect,
  NSpace,
  NSwitch,
  NTag
} from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import { fetchDeleteProduct, fetchGetProducts, fetchSaveProduct } from '@/service/api';

defineOptions({ name: 'ManageProducts' });

const isMobile = useMediaQuery('(max-width: 767px)');
const loading = ref(false);
const products = ref<Api.Shop.Product[]>([]);

const showForm = ref(false);
const saving = ref(false);
const editingId = ref<number | null>(null);
const form = ref<Api.Shop.ProductPayload>({
  name: '',
  kind: 'points_pack',
  points: 100,
  quota: 0,
  price_cents: 100,
  enabled: true,
  sort_order: 0,
  description: ''
});

const kindOptions = [
  { label: '积分包（购买）', value: 'points_pack' },
  { label: '兑换抽奖次数', value: 'exchange_quota' }
];

const kindLabel: Record<string, string> = {
  points_pack: '积分包',
  exchange_quota: '兑换次数'
};

const modalWidth = computed(() => (isMobile.value ? 'calc(100vw - 24px)' : '560px'));

async function load() {
  loading.value = true;
  const { data, error } = await fetchGetProducts();
  loading.value = false;

  if (error || !data) {
    window.$message?.error('商品加载失败');
    return;
  }

  products.value = data;
}

function openForm(row?: Api.Shop.Product) {
  editingId.value = row?.id ?? null;
  form.value = row
    ? {
        name: row.name,
        kind: row.kind,
        points: row.points,
        quota: row.quota,
        price_cents: row.price_cents,
        enabled: row.enabled,
        sort_order: row.sort_order,
        description: row.description
      }
    : {
        name: '',
        kind: 'points_pack',
        points: 100,
        quota: 0,
        price_cents: 100,
        enabled: true,
        sort_order: 0,
        description: ''
      };
  showForm.value = true;
}

async function save() {
  if (!form.value.name.trim()) {
    window.$message?.error('名称不能为空');
    return;
  }

  saving.value = true;
  const { error } = await fetchSaveProduct(editingId.value, { ...form.value });
  saving.value = false;

  if (error) {
    window.$message?.error(error?.message || '保存失败');
    return;
  }

  window.$message?.success('已保存');
  showForm.value = false;
  load();
}

function remove(row: Api.Shop.Product) {
  window.$dialog?.warning({
    title: '删除商品',
    content: `确定删除「${row.name}」吗？已有订单的商品不能删除，只能下架。`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { error } = await fetchDeleteProduct(row.id);

      if (error) {
        window.$message?.error(error?.message || '删除失败');
        return;
      }

      window.$message?.success('已删除');
      load();
    }
  });
}

const columns: DataTableColumns<Api.Shop.Product> = [
  { key: 'name', title: '商品', minWidth: 150 },
  { key: 'kind', title: '类型', width: 110, render: row => kindLabel[row.kind] || row.kind },
  { key: 'points', title: '积分', width: 90, align: 'right' },
  { key: 'quota', title: '抽奖次数', width: 100, align: 'right', render: row => (row.quota ? row.quota : '-') },
  { key: 'price', title: '价格', width: 90, align: 'right', render: row => (row.price_cents ? `¥${row.price}` : '-') },
  {
    key: 'enabled',
    title: '启用',
    width: 80,
    align: 'center',
    render: row => (
      <NTag type={row.enabled ? 'success' : 'warning'} size="small">
        {row.enabled ? '启用' : '停用'}
      </NTag>
    )
  },
  { key: 'sort_order', title: '排序', width: 80, align: 'right' },
  {
    key: 'operate',
    title: '操作',
    width: 140,
    align: 'center',
    render: row => (
      <NSpace justify="center" size="small">
        <NButton size="small" onClick={() => openForm(row)}>
          编辑
        </NButton>
        <NButton size="small" type="error" ghost onClick={() => remove(row)}>
          删除
        </NButton>
      </NSpace>
    )
  }
];

onMounted(load);
onActivated(load);
</script>

<template>
  <div class="p-16px">
    <NCard title="商品管理" :bordered="false" size="small">
      <div class="mb-12px flex items-center justify-between gap-8px">
        <span class="text-13px op-60">积分包用于购买；兑换项消耗积分增加抽奖次数。</span>
        <NButton type="primary" size="small" @click="openForm()">新增商品</NButton>
      </div>

      <div class="flex flex-col gap-8px md:hidden">
        <div v-for="row in products" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
          <div class="flex items-center justify-between gap-8px">
            <div class="min-w-0">
              <div class="truncate font-medium">{{ row.name }}</div>
              <div class="mt-2px text-12px op-60">
                {{ kindLabel[row.kind] }} · {{ row.points }} 积分
                <span v-if="row.quota"> · 抽奖 +{{ row.quota }}</span>
                <span v-if="row.price_cents"> · ¥{{ row.price }}</span>
              </div>
            </div>
            <NTag :type="row.enabled ? 'success' : 'warning'" size="tiny">
              {{ row.enabled ? '启用' : '停用' }}
            </NTag>
          </div>
          <div class="mt-8px flex justify-end gap-8px">
            <NButton size="tiny" @click="openForm(row)">编辑</NButton>
            <NButton size="tiny" type="error" ghost @click="remove(row)">删除</NButton>
          </div>
        </div>
        <div v-if="!products.length" class="py-24px text-center op-60">暂无商品</div>
      </div>

      <div class="hidden md:block">
        <NDataTable
          :columns="columns"
          :data="products"
          :loading="loading"
          :row-key="row => row.id"
          :bordered="false"
          size="small"
        />
      </div>
    </NCard>

    <NModal
      v-model:show="showForm"
      preset="card"
      :title="editingId ? '编辑商品' : '新增商品'"
      :style="{ width: modalWidth }"
    >
      <NForm label-placement="top">
        <NFormItem label="名称" required>
          <NInput v-model:value="form.name" maxlength="80" />
        </NFormItem>
        <NGrid :cols="isMobile ? 1 : 2" :x-gap="16">
          <NGridItem>
            <NFormItem label="类型">
              <NSelect v-model:value="form.kind" :options="kindOptions" />
            </NFormItem>
          </NGridItem>
          <NGridItem>
            <NFormItem :label="form.kind === 'exchange_quota' ? '消耗积分' : '获得积分'">
              <NInputNumber v-model:value="form.points" :min="0" :max="10000000" class="w-full" />
            </NFormItem>
          </NGridItem>
          <NGridItem v-if="form.kind === 'exchange_quota'">
            <NFormItem label="兑换抽奖次数">
              <NInputNumber v-model:value="form.quota" :min="1" :max="1000000" class="w-full" />
            </NFormItem>
          </NGridItem>
          <NGridItem v-if="form.kind === 'points_pack'">
            <NFormItem label="价格（分）">
              <NInputNumber v-model:value="form.price_cents" :min="1" :max="100000000" class="w-full" />
            </NFormItem>
          </NGridItem>
          <NGridItem>
            <NFormItem label="排序">
              <NInputNumber v-model:value="form.sort_order" :min="-99999" :max="99999" class="w-full" />
            </NFormItem>
          </NGridItem>
          <NGridItem>
            <NFormItem label="启用">
              <NSwitch v-model:value="form.enabled" />
            </NFormItem>
          </NGridItem>
        </NGrid>
        <NFormItem label="描述">
          <NInput v-model:value="form.description" type="textarea" :rows="2" maxlength="255" />
        </NFormItem>
        <div class="text-12px op-60">价格按“分”填写，例如 9.90 元 = 990。</div>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showForm = false">取消</NButton>
          <NButton type="primary" :loading="saving" @click="save">保存</NButton>
        </NSpace>
      </template>
    </NModal>
  </div>
</template>

<style scoped></style>
