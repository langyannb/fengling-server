<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { fetchGetNotice, fetchUpdateNotice } from '@/service/api';

defineOptions({ name: 'ManageNotice' });

const loading = ref(false);
const saving = ref(false);
const loadError = ref(false);

const form = ref<Api.Content.Notice>({ content: '', mode: 'every', enabled: true });

const isMobile = useMediaQuery('(max-width: 767px)');
const gridCols = computed(() => (isMobile.value ? 1 : 2));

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
  if (!form.value.content.trim()) {
    window.$message?.error('公告内容不能为空');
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

        <NForm label-placement="top" class="max-w-860px">
          <NGrid :cols="gridCols" :x-gap="16">
            <NGridItem>
              <NFormItem label="展示频率">
                <NInput v-model:value="form.mode" placeholder="every / once" maxlength="20" />
              </NFormItem>
            </NGridItem>
            <NGridItem>
              <NFormItem label="启用">
                <NSwitch v-model:value="form.enabled" />
              </NFormItem>
            </NGridItem>
          </NGrid>

          <NFormItem label="公告内容">
            <NInput
              v-model:value="form.content"
              type="textarea"
              :rows="14"
              placeholder="支持 HTML，例如 <div>...</div>"
              class="font-mono"
            />
          </NFormItem>

          <NAlert type="info" :bordered="false" class="mb-16px">
            内容按 HTML 原样下发到客户端，请只粘贴可信来源的代码。
          </NAlert>

          <NSpace>
            <NButton type="primary" :loading="saving" @click="handleSave">保存</NButton>
            <NButton :disabled="loading" @click="load">刷新</NButton>
          </NSpace>
        </NForm>
      </NSpin>
    </NCard>
  </div>
</template>

<style scoped></style>
