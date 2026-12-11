<script setup lang="tsx">
import { computed, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import {
  NButton,
  NDataTable,
  NInput,
  NModal,
  NPagination,
  NSelect,
  NSpace,
  NTabPane,
  NTabs,
  NTag
} from 'naive-ui';
import type { DataTableColumns } from 'naive-ui';
import {
  fetchDeleteLotteryCode,
  fetchGetLotteryConfig,
  fetchGetLotteryCodes,
  fetchGetLotteryDraws,
  fetchGetPrizes,
  fetchImportLotteryCodes,
  fetchUpdateLotteryConfig
} from '@/service/api';

defineOptions({ name: 'ManageLottery' });

const isMobile = useMediaQuery('(max-width: 767px)');

const tab = ref('config');

const configLoading = ref(false);
const configSaving = ref(false);
const config = ref<Api.Social.LotteryConfig>({
  enabled: false,
  title: '',
  content: '',
  per_user_limit: 0,
  daily_limit: 0,
  week_limit: 0,
  cooldown_seconds: 0,
  success_text: '',
  empty_text: ''
});

async function loadConfig() {
  configLoading.value = true;
  const { data, error } = await fetchGetLotteryConfig();

  if (!error && data) config.value = data;
  else window.$message?.error('活动配置加载失败');

  configLoading.value = false;
}

async function saveConfig() {
  if (!config.value.title.trim()) {
    window.$message?.error('标题不能为空');
    return;
  }

  configSaving.value = true;
  const { data, error } = await fetchUpdateLotteryConfig({ ...config.value });
  configSaving.value = false;

  if (error) {
    window.$message?.error('保存失败');
    return;
  }

  if (data) config.value = data;
  window.$message?.success('保存成功');
}
const prizes = ref<Api.Social.Prize[]>([]);

const codeLoading = ref(false);
const codes = ref<Api.Social.Code[]>([]);
const codeTotal = ref(0);
const codePage = ref(1);
const codeSize = ref(20);
const codePrize = ref<number | null>(null);
const codeUsed = ref<number | ''>('');
const codeKeyword = ref('');

const drawLoading = ref(false);
const draws = ref<Api.Social.Draw[]>([]);
const drawTotal = ref(0);
const drawPage = ref(1);
const drawSize = ref(20);
const drawPrize = ref<number | null>(null);

const showImport = ref(false);
const importPrize = ref<number | null>(null);
const importText = ref('');
const importing = ref(false);
const modalWidth = computed(() => (isMobile.value ? 'calc(100vw - 24px)' : '620px'));

const prizeOptions = computed(() => prizes.value.map(item => ({ label: item.name, value: item.id })));

const usedOptions = [
  { label: '全部状态', value: '' },
  { label: '未使用', value: 0 },
  { label: '已使用', value: 1 }
];

async function loadPrizes() {
  const { data, error } = await fetchGetPrizes();
  if (!error && data) prizes.value = data;
  else window.$message?.error('奖品加载失败');
}

async function loadCodes() {
  codeLoading.value = true;

  const { data, error } = await fetchGetLotteryCodes({
    page: codePage.value,
    pageSize: codeSize.value,
    prize_id: codePrize.value,
    used: codeUsed.value === '' ? null : codeUsed.value,
    keyword: codeKeyword.value || undefined
  });

  if (!error && data) {
    codes.value = data.items;
    codeTotal.value = data.total;
  } else {
    window.$message?.error('卡密加载失败');
  }

  codeLoading.value = false;
}

async function loadDraws() {
  drawLoading.value = true;

  const { data, error } = await fetchGetLotteryDraws({
    page: drawPage.value,
    pageSize: drawSize.value,
    prize_id: drawPrize.value
  });

  if (!error && data) {
    draws.value = data.items;
    drawTotal.value = data.total;
  } else {
    window.$message?.error('中奖记录加载失败');
  }

  drawLoading.value = false;
}

function handleCodeSearch() {
  codePage.value = 1;
  loadCodes();
}

function handleDrawSearch() {
  drawPage.value = 1;
  loadDraws();
}

function handleDeleteCode(row: Api.Social.Code) {
  window.$dialog?.warning({
    title: '删除卡密',
    content: `确定删除卡密「${row.code}」吗？${row.user_id ? '该卡密已被领取！' : ''}`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { error, data } = await fetchDeleteLotteryCode(row.id);

      if (error || !data) {
        window.$message?.error('删除失败');
        return;
      }

      window.$message?.success('已删除');
      loadCodes();
      loadPrizes();
    }
  });
}

function openImport() {
  importPrize.value = codePrize.value;
  importText.value = '';
  showImport.value = true;
}

async function handleImport() {
  if (!importPrize.value) {
    window.$message?.error('请选择奖品');
    return;
  }

  if (!importText.value.trim()) {
    window.$message?.error('请粘贴卡密');
    return;
  }

  importing.value = true;
  const { data, error } = await fetchImportLotteryCodes(importPrize.value, importText.value);
  importing.value = false;

  if (error || !data) {
    window.$message?.error('导入失败');
    return;
  }

  window.$message?.success(`导入 ${data.inserted} 条，重复 ${data.duplicated} 条`);
  showImport.value = false;
  loadCodes();
  loadPrizes();
}

const prizeColumns: DataTableColumns<Api.Social.Prize> = [
  { key: 'name', title: '奖品', minWidth: 140 },
  { key: 'card_type', title: '类型', width: 100 },
  { key: 'weight', title: '权重', width: 80, align: 'right' },
  {
    key: 'stock',
    title: '库存',
    width: 120,
    align: 'right',
    render: row => `${row.code_total - row.code_used} / ${row.code_total}`
  },
  {
    key: 'is_active',
    title: '启用',
    width: 90,
    align: 'center',
    render: row => (
      <NTag type={row.is_active ? 'success' : 'warning'} size="small">
        {row.is_active ? '启用' : '停用'}
      </NTag>
    )
  }
];

const codeColumns: DataTableColumns<Api.Social.Code> = [
  { key: 'code', title: '卡密', minWidth: 220, ellipsis: { tooltip: true } },
  { key: 'prize_name', title: '奖品', width: 120 },
  {
    key: 'state',
    title: '状态',
    width: 110,
    align: 'center',
    render: row => (
      <NTag type={row.user_id ? 'warning' : 'success'} size="small">
        {row.user_id ? '已领取' : '未使用'}
      </NTag>
    )
  },
  { key: 'created_at', title: '导入时间', width: 160, render: row => row.created_at.slice(0, 16) },
  {
    key: 'operate',
    title: '操作',
    width: 90,
    align: 'center',
    render: row => (
      <NButton type="error" ghost size="small" onClick={() => handleDeleteCode(row)}>
        删除
      </NButton>
    )
  }
];

const drawColumns: DataTableColumns<Api.Social.Draw> = [
  { key: 'user', title: '用户', width: 140, render: row => row.nickname || row.username || `#${row.user_id}` },
  { key: 'prize_name', title: '奖品', width: 130 },
  { key: 'code', title: '卡密', minWidth: 220, ellipsis: { tooltip: true } },
  { key: 'created_at', title: '中奖时间', width: 160, render: row => row.created_at.slice(0, 16) }
];

onMounted(() => {
  loadConfig();
  loadPrizes();
  loadCodes();
  loadDraws();
});
</script>

<template>
  <div class="p-16px">
    <NCard title="抽奖管理" :bordered="false" size="small">
      <NTabs v-model:value="tab" type="line">
        <NTabPane name="config" tab="活动配置">
          <NSpin :show="configLoading">
            <NForm label-placement="top" class="max-w-760px">
              <NSpace align="center" class="mb-12px">
                <span>启用抽奖</span>
                <NSwitch v-model:value="config.enabled" />
              </NSpace>

              <NFormItem label="标题" required>
                <NInput v-model:value="config.title" maxlength="50" placeholder="活动标题" />
              </NFormItem>

              <NFormItem label="说明">
                <NInput v-model:value="config.content" type="textarea" :rows="4" maxlength="2000" placeholder="活动说明" />
              </NFormItem>

              <NGrid :cols="isMobile ? 1 : 2" :x-gap="16">
                <NGridItem>
                  <NFormItem label="每人上限">
                    <NInputNumber v-model:value="config.per_user_limit" :min="0" :max="9999" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="每日次数">
                    <NInputNumber v-model:value="config.daily_limit" :min="0" :max="999" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="每周次数">
                    <NInputNumber v-model:value="config.week_limit" :min="0" :max="999" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="冷却（秒）">
                    <NInputNumber v-model:value="config.cooldown_seconds" :min="0" :max="86400" class="w-full" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="成功文案">
                    <NInput v-model:value="config.success_text" maxlength="200" />
                  </NFormItem>
                </NGridItem>
                <NGridItem>
                  <NFormItem label="抽空文案">
                    <NInput v-model:value="config.empty_text" maxlength="200" />
                  </NFormItem>
                </NGridItem>
              </NGrid>

              <NSpace>
                <NButton type="primary" :loading="configSaving" @click="saveConfig">保存配置</NButton>
                <NButton :disabled="configLoading" @click="loadConfig">刷新</NButton>
              </NSpace>
            </NForm>
          </NSpin>
        </NTabPane>

        <NTabPane name="prizes" tab="奖品">
          <div class="flex flex-col gap-8px md:hidden">
            <div v-for="row in prizes" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
              <div class="flex items-center justify-between gap-8px">
                <span class="truncate font-medium">{{ row.name }}</span>
                <NTag :type="row.is_active ? 'success' : 'warning'" size="tiny">
                  {{ row.is_active ? '启用' : '停用' }}
                </NTag>
              </div>
              <div class="mt-4px text-12px op-60">
                {{ row.card_type }} · 权重 {{ row.weight }} · 库存 {{ row.code_total - row.code_used }}/{{ row.code_total }}
              </div>
            </div>
            <div v-if="!prizes.length" class="py-24px text-center op-60">暂无数据</div>
          </div>
          <div class="hidden md:block">
            <NDataTable
              :columns="prizeColumns"
              :data="prizes"
              :row-key="row => row.id"
              :bordered="false"
              size="small"
            />
          </div>
        </NTabPane>

        <NTabPane name="codes" tab="卡密">
          <NSpace class="mb-16px" align="center">
            <NInput
              v-model:value="codeKeyword"
              placeholder="搜索卡密"
              clearable
              style="width: 200px"
              @keyup.enter="handleCodeSearch"
              @clear="handleCodeSearch"
            />
            <NSelect
              v-model:value="codePrize"
              :options="prizeOptions"
              placeholder="全部奖品"
              clearable
              style="width: 150px"
              @update:value="handleCodeSearch"
            />
            <NSelect v-model:value="codeUsed" :options="usedOptions" style="width: 130px" @update:value="handleCodeSearch" />
            <NButton type="primary" @click="handleCodeSearch">搜索</NButton>
            <NButton @click="openImport">批量导入</NButton>
          </NSpace>

          <div class="flex flex-col gap-8px md:hidden">
            <div v-for="row in codes" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
              <div class="flex items-center justify-between gap-8px">
                <div class="min-w-0 flex-1">
                  <div class="truncate font-mono text-12px">{{ row.code }}</div>
                  <div class="mt-4px text-12px op-60">
                    {{ row.prize_name }} · {{ row.user_id ? '已领取' : '未使用' }} · {{ row.created_at.slice(0, 10) }}
                  </div>
                </div>
                <NButton size="tiny" type="error" ghost class="flex-shrink-0" @click="handleDeleteCode(row)">
                  删除
                </NButton>
              </div>
            </div>
            <div v-if="!codes.length" class="py-24px text-center op-60">暂无数据</div>
          </div>
          <div class="hidden md:block">
            <NDataTable
              :columns="codeColumns"
              :data="codes"
              :loading="codeLoading"
              :row-key="row => row.id"
              :bordered="false"
              size="small"
            />
          </div>

          <div class="mt-16px flex justify-end">
            <NPagination
              v-model:page="codePage"
              v-model:page-size="codeSize"
              :item-count="codeTotal"
              :page-sizes="[20, 50, 100]"
              :prefix="() => `共 ${codeTotal} 条`"
              @update:page="loadCodes"
              @update:page-size="handleCodeSearch"
            />
          </div>
        </NTabPane>

        <NTabPane name="draws" tab="中奖记录">
          <NSpace class="mb-16px" align="center">
            <NSelect
              v-model:value="drawPrize"
              :options="prizeOptions"
              placeholder="全部奖品"
              clearable
              style="width: 160px"
              @update:value="handleDrawSearch"
            />
            <NButton type="primary" @click="handleDrawSearch">筛选</NButton>
          </NSpace>

          <div class="flex flex-col gap-8px md:hidden">
            <div v-for="row in draws" :key="row.id" class="rounded-8px bg-#f7f8fa p-12px dark:bg-#1f1f23">
              <div class="flex items-center justify-between gap-8px">
                <span class="truncate font-medium">{{ row.nickname || row.username || `#${row.user_id}` }}</span>
                <span class="flex-shrink-0 text-12px op-60">{{ row.created_at.slice(0, 16) }}</span>
              </div>
              <div class="mt-4px break-all text-12px">
                {{ row.prize_name }} · <span class="font-mono">{{ row.code }}</span>
              </div>
            </div>
            <div v-if="!draws.length" class="py-24px text-center op-60">暂无数据</div>
          </div>
          <div class="hidden md:block">
            <NDataTable
              :columns="drawColumns"
              :data="draws"
              :loading="drawLoading"
              :row-key="row => row.id"
              :bordered="false"
              size="small"
            />
          </div>

          <div class="mt-16px flex justify-end">
            <NPagination
              v-model:page="drawPage"
              v-model:page-size="drawSize"
              :item-count="drawTotal"
              :page-sizes="[20, 50, 100]"
              :prefix="() => `共 ${drawTotal} 条`"
              @update:page="loadDraws"
              @update:page-size="handleDrawSearch"
            />
          </div>
        </NTabPane>
      </NTabs>
    </NCard>

    <NModal v-model:show="showImport" preset="card" title="批量导入卡密" :style="{ width: modalWidth }">
      <NForm label-placement="top">
        <NFormItem label="奖品" required>
          <NSelect v-model:value="importPrize" :options="prizeOptions" placeholder="选择奖品" class="w-full" />
        </NFormItem>
        <NFormItem label="卡密" required>
          <NInput
            v-model:value="importText"
            type="textarea"
            :rows="8"
            placeholder="一行一个卡密，自动去重、跳过已存在的卡密"
            class="w-full font-mono"
          />
        </NFormItem>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showImport = false">取消</NButton>
          <NButton type="primary" :loading="importing" @click="handleImport">导入</NButton>
        </NSpace>
      </template>
    </NModal>
  </div>
</template>

<style scoped></style>
