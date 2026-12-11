<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { fetchGetVersion, fetchUpdateVersion, fetchUploadFile } from '@/service/api';

defineOptions({ name: 'ManageVersion' });

const isMobile = useMediaQuery('(max-width: 767px)');

const loading = ref(false);
const saving = ref(false);
const uploading = ref(false);
const loadError = ref(false);
const apkInput = ref<HTMLInputElement>();
const saved = ref(false);

const formData = ref<Api.Content.Version>({
  version: '',
  url: '',
  update_log: '',
  update_mode: 'internal',
  force_update: false,
  size_mb: 0,
  release_date: ''
});

const modeOptions = [
  { label: '应用内更新', value: 'internal' },
  { label: '外部下载', value: 'external' }
];

const gridCols = computed(() => (isMobile.value ? 1 : 2));

async function load() {
  loading.value = true;
  loadError.value = false;

  const { data, error } = await fetchGetVersion();

  if (!error && data) {
    Object.assign(formData.value, data);
    saved.value = true;
  } else {
    loadError.value = true;
    window.$message?.error('版本配置加载失败');
  }

  loading.value = false;
}

async function handleApkChange(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0];
  (event.target as HTMLInputElement).value = '';

  if (!file) return;

  uploading.value = true;
  const { data, error } = await fetchUploadFile(file);
  uploading.value = false;

  if (error || !data) {
    window.$message?.error('上传失败');
    return;
  }

  formData.value.url = data.url;
  window.$message?.success('APK 已上传');
}

async function handleSave() {
  if (!formData.value.version.trim()) {
    window.$message?.error('版本号不能为空');
    return;
  }

  if (!formData.value.url.trim()) {
    window.$message?.error('请填写或上传 APK 地址');
    return;
  }

  saving.value = true;
  const { data, error } = await fetchUpdateVersion({ ...formData.value });
  saving.value = false;

  if (error) {
    window.$message?.error('保存失败');
    return;
  }

  if (data) Object.assign(formData.value, data);
  window.$message?.success('保存成功');
}

onMounted(load);
</script>

<template>
  <div class="p-16px">
    <NCard title="版本发布" :bordered="false" size="small">
      <NSpin :show="loading">
        <NAlert v-if="loadError" type="error" class="mb-16px">
          加载失败，请刷新重试
          <NButton text type="primary" class="ml-8px" @click="load">重试</NButton>
        </NAlert>

        <NForm label-placement="top" class="max-w-720px" :disabled="!saved">
          <NGrid :cols="gridCols" :x-gap="16">
            <NGridItem>
              <NFormItem label="版本号" required>
                <NInput v-model:value="formData.version" placeholder="1.2.0" maxlength="50" />
              </NFormItem>
            </NGridItem>
            <NGridItem>
              <NFormItem label="文件大小 (MB)">
                <NInputNumber v-model:value="formData.size_mb" :min="0" :step="0.1" class="w-full" />
              </NFormItem>
            </NGridItem>
            <NGridItem>
              <NFormItem label="发布日期">
                <NInput v-model:value="formData.release_date" placeholder="YYYY-MM-DD" />
              </NFormItem>
            </NGridItem>
            <NGridItem>
              <NFormItem label="更新方式">
                <NSelect v-model:value="formData.update_mode" :options="modeOptions" />
              </NFormItem>
            </NGridItem>
          </NGrid>

          <NFormItem label="下载地址" required>
            <div class="w-full">
              <NInput v-model:value="formData.url" placeholder="https://.../app.apk" />
              <div class="mt-8px flex items-center gap-8px">
                <NButton size="small" :loading="uploading" @click="apkInput?.click()">上传 APK</NButton>
                <span class="text-12px op-60">上传后自动填入地址</span>
                <input
                  ref="apkInput"
                  type="file"
                  accept=".apk,application/vnd.android.package-archive"
                  class="hidden"
                  @change="handleApkChange"
                />
              </div>
            </div>
          </NFormItem>

          <NFormItem label="强制更新">
            <NSwitch v-model:value="formData.force_update" />
          </NFormItem>

          <NFormItem label="更新说明">
            <NInput v-model:value="formData.update_log" type="textarea" :rows="5" placeholder="本次更新内容" />
          </NFormItem>

          <NSpace>
            <NButton type="primary" :loading="saving" :disabled="!saved" @click="handleSave">保存</NButton>
            <NButton :disabled="loading" @click="load">刷新</NButton>
          </NSpace>
        </NForm>
      </NSpin>
    </NCard>
  </div>
</template>

<style scoped></style>
