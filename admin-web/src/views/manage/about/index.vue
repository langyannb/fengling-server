<script setup lang="ts">
import { computed, onMounted, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { fetchGetAbout, fetchUpdateAbout } from '@/service/api';

defineOptions({ name: 'ManageAbout' });

const isMobile = useMediaQuery('(max-width: 767px)');

const loading = ref(false);
const saving = ref(false);
const loadError = ref(false);

const form = ref<Api.Content.About>({
  app_name: '',
  intro: '',
  qq_group: '',
  qq_key: '',
  qq_url: '',
  qq_channel: '',
  website: '',
  github: '',
  feedback: '',
  donate: '',
  banner_text: '',
  banner_sub: ''
});

const gridCols = computed(() => (isMobile.value ? 1 : 2));

async function load() {
  loading.value = true;
  loadError.value = false;

  const { data, error } = await fetchGetAbout();

  if (!error && data) {
    form.value = data;
  } else {
    loadError.value = true;
    window.$message?.error('联系信息加载失败');
  }

  loading.value = false;
}

async function handleSave() {
  saving.value = true;
  const { data, error } = await fetchUpdateAbout({ ...form.value });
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
    <NCard title="关于 / 联系方式" :bordered="false" size="small">
      <NSpin :show="loading">
        <NAlert v-if="loadError" type="error" class="mb-16px">
          加载失败，请重试
          <NButton text type="primary" class="ml-8px" @click="load">重试</NButton>
        </NAlert>

        <NAlert type="info" :bordered="false" class="mb-16px">
          只配置客户端实际读取的字段。源码 / 反馈链接由客户端写死，不在这里配置。
        </NAlert>

        <NForm label-placement="top" class="max-w-720px">
          <div class="mb-16px font-medium">社区</div>
          <NGrid :cols="gridCols" :x-gap="16">
            <NGridItem>
              <NFormItem label="QQ 群号">
                <NInput v-model:value="form.qq_group" placeholder="群号" maxlength="30" />
              </NFormItem>
            </NGridItem>
            <NGridItem>
              <NFormItem label="QQ 频道">
                <NInput v-model:value="form.qq_channel" placeholder="https://pd.qq.com/..." />
              </NFormItem>
            </NGridItem>
            <NGridItem>
              <NFormItem label="捐赠 / 赞赏链接">
                <NInput v-model:value="form.donate" placeholder="https://" />
              </NFormItem>
            </NGridItem>
          </NGrid>

          <div class="mb-16px mt-8px font-medium">关于页头部</div>
          <NGrid :cols="gridCols" :x-gap="16">
            <NGridItem>
              <NFormItem label="标题">
                <NInput v-model:value="form.banner_text" placeholder="标题" maxlength="100" />
              </NFormItem>
            </NGridItem>
            <NGridItem>
              <NFormItem label="副标题">
                <NInput v-model:value="form.banner_sub" placeholder="副标题" maxlength="100" />
              </NFormItem>
            </NGridItem>
          </NGrid>

          <NSpace class="mt-8px">
            <NButton type="primary" :loading="saving" @click="handleSave">保存</NButton>
            <NButton :disabled="loading" @click="load">刷新</NButton>
          </NSpace>
        </NForm>
      </NSpin>
    </NCard>
  </div>
</template>

<style scoped></style>
