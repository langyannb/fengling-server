<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { fetchGetNotice, fetchUpdateNotice } from '@/service/api';

defineOptions({ name: 'ManageNotice' });

const loading = ref(false);
const saving = ref(false);
const loadError = ref(false);

const form = ref<Api.Content.Notice>({ content: '', mode: 'every', enabled: true });

const modeOptions = [
  { label: '每次启动', value: 'every' },
  { label: '每天一次', value: 'daily' },
  { label: '仅一次', value: 'once' }
];

async function load() {
  loading.value = true;
  loadError.value = false;

  const { data, error } = await fetchGetNotice();

  if (!error && data) {
    form.value = data;
  } else {
    loadError.value = true;
    window.$message?.error('公告加载失败');
  }

  loading.value = false;
}

async function handleSave() {
  if (form.value.enabled && !form.value.content.trim()) {
    window.$message?.error('启用公告时内容不能为空');
    return;
  }

  saving.value = true;
  const { data, error } = await fetchUpdateNotice({ ...form.value });
  saving.value = false;

  if (error) {
    window.$message?.error('保存失败');
    return;
  }

  if (data) form.value = data;
  window.$message?.success('保存成功');
}

onMounted(load);
</script>

<template>
  <div class="p-16px">
    <NCard title="公告设置" :bordered="false" size="small">
      <NSpin :show="loading">
        <NAlert v-if="loadError" type="error" class="mb-16px">
          加载失败，请重试
          <NButton text type="primary" class="ml-8px" @click="load">重试</NButton>
        </NAlert>

        <NAlert type="info" :bordered="false" class="mb-16px">
          客户端启动时弹窗展示，纯文本，直接写内容即可。
        </NAlert>

        <div class="grid gap-20px md:grid-cols-2">
          <NForm label-placement="top">
            <NFormItem label="启用">
              <div class="flex items-center gap-10px">
                <NSwitch v-model:value="form.enabled" />
                <span class="text-13px text-gray">{{ form.enabled ? '客户端启动时会弹窗' : '已停用，不弹窗' }}</span>
              </div>
            </NFormItem>

            <NFormItem label="展示频率">
              <NSelect v-model:value="form.mode" :options="modeOptions" class="w-full" />
            </NFormItem>

            <NFormItem label="内容">
              <NInput
                v-model:value="form.content"
                type="textarea"
                :rows="12"
                maxlength="5000"
                show-count
                placeholder="直接输入公告内容，可换行"
              />
            </NFormItem>
          </NForm>

          <div>
            <div class="mb-8px flex items-center justify-between">
              <span class="text-14px font-600">客户端预览</span>
              <NTag v-if="!form.enabled" type="warning" size="small" :bordered="false">已停用</NTag>
            </div>
            <div class="rounded-16px bg-white p-0 shadow-lg dark:bg-#1f1f23">
              <div class="flex items-center justify-between border-b border-#eef0f3 px-20px py-12px dark:border-#2a2a2e">
                <span class="text-18px font-600">公告</span>
                <span class="text-18px text-gray">×</span>
              </div>
              <div
                class="min-h-140px whitespace-pre-wrap break-words px-20px py-16px text-14px leading-6"
                :class="form.content ? '' : 'text-gray'"
              >
                {{ form.content || '公告内容会显示在这里' }}
              </div>
              <div class="px-20px pb-20px">
                <div class="rounded-12px bg-primary py-10px text-center text-14px text-white">知道了</div>
              </div>
            </div>
            <div class="mt-8px text-12px text-gray">预览仅模拟客户端弹窗样式，实际以客户端为准。</div>
          </div>
        </div>

        <NSpace class="mt-20px">
          <NButton type="primary" :loading="saving" @click="handleSave">保存</NButton>
          <NButton :disabled="loading" @click="load">刷新</NButton>
        </NSpace>
      </NSpin>
    </NCard>
  </div>
</template>

<style scoped></style>
