<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { fetchCreateBanner, fetchUpdateBanner, fetchUploadFile } from '@/service/api';

defineOptions({ name: 'BannerForm' });

const show = defineModel<boolean>('show', { required: true });

const isMobile = useMediaQuery('(max-width: 767px)');
const drawerWidth = computed(() => (isMobile.value ? '100vw' : 460));
const gridCols = computed(() => (isMobile.value ? 1 : 2));
const contentStyle = computed(() => (isMobile.value ? { padding: '16px' } : undefined));
const footerStyle = computed(() =>
  isMobile.value
    ? { padding: '12px 16px', paddingBottom: 'calc(12px + env(safe-area-inset-bottom))' }
    : undefined
);

const props = defineProps<{ record: Api.Content.Banner | null }>();

const emit = defineEmits<{ saved: [] }>();

const formData = ref<Api.Content.BannerPayload>({
  image: '',
  title: '',
  app_id: null,
  url: '',
  sort_order: 0,
  is_active: true
});

const saving = ref(false);
const uploading = ref(false);
const imageInput = ref<HTMLInputElement>();

watch(show, value => {
  if (!value) return;

  Object.assign(formData.value, { image: '', title: '', app_id: null, url: '', sort_order: 0, is_active: true });

  if (props.record) {
    Object.assign(formData.value, {
      image: props.record.image,
      title: props.record.title,
      app_id: props.record.app_id,
      url: props.record.url,
      sort_order: props.record.sort_order,
      is_active: props.record.is_active
    });
  }
});

async function handleImageChange(event: Event) {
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

  formData.value.image = data.url;
}

async function handleSave() {
  if (!formData.value.image) {
    window.$message?.error('请上传轮播图片');
    return;
  }

  saving.value = true;

  const { error } = props.record
    ? await fetchUpdateBanner(props.record.id, { ...formData.value })
    : await fetchCreateBanner({ ...formData.value });

  saving.value = false;

  if (error) {
    window.$message?.error('保存失败');
    return;
  }

  window.$message?.success('保存成功');
  show.value = false;
  emit('saved');
}
</script>

<template>
  <NDrawer v-model:show="show" :width="drawerWidth">
    <NDrawerContent title="轮播图" closable :body-content-style="contentStyle" :footer-style="footerStyle">
      <NForm label-placement="top">
        <NFormItem label="图片" required>
          <div>
            <img v-if="formData.image" :src="formData.image" class="mb-8px h-90px rd-8px object-cover" />
            <div>
              <NButton :loading="uploading" @click="imageInput?.click()">上传图片</NButton>
              <input ref="imageInput" type="file" accept="image/*" class="hidden" @change="handleImageChange" />
            </div>
          </div>
        </NFormItem>

        <NFormItem label="标题">
          <NInput v-model:value="formData.title" placeholder="轮播标题" maxlength="100" />
        </NFormItem>

        <NFormItem label="跳转链接">
          <NInput v-model:value="formData.url" placeholder="https://" maxlength="500" />
        </NFormItem>

        <NGrid :cols="gridCols" :x-gap="16">
          <NGridItem>
            <NFormItem label="关联软件 ID">
              <NInputNumber v-model:value="formData.app_id" :min="1" class="w-full" clearable />
            </NFormItem>
          </NGridItem>
          <NGridItem>
            <NFormItem label="排序">
              <NInputNumber v-model:value="formData.sort_order" class="w-full" />
            </NFormItem>
          </NGridItem>
        </NGrid>

        <NFormItem label="启用">
          <NSwitch v-model:value="formData.is_active" />
        </NFormItem>
      </NForm>

      <template #footer>
        <NSpace>
          <NButton type="primary" :loading="saving" @click="handleSave">保存</NButton>
          <NButton @click="show = false">取消</NButton>
        </NSpace>
      </template>
    </NDrawerContent>
  </NDrawer>
</template>

<style scoped></style>
