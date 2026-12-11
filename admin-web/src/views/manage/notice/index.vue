<script setup lang="ts">
import { onMounted, ref } from 'vue';
import { fetchGetNotice, fetchUpdateNotice } from '@/service/api';

defineOptions({ name: 'ManageNotice' });

const loading = ref(false);
const saving = ref(false);
const loadError = ref(false);

const form = ref<Api.Content.Notice>({ content: '', mode: 'every', enabled: true });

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

        <NAlert type="info" :bordered="false" class="mb-16px">
          客户端会在「关于」页底部显示这段文字，纯文本即可，不需要 HTML。
        </NAlert>

        <NForm label-placement="top" class="max-w-720px">
          <NFormItem label="公告内容">
            <NInput
              v-model:value="form.content"
              type="textarea"
              :rows="10"
              placeholder="公告内容"
            />
          </NFormItem>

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
