<script setup lang="ts">
import { computed, onActivated, onMounted, reactive, ref } from 'vue';
import { useMediaQuery } from '@vueuse/core';
import { useRoute, useRouter } from 'vue-router';
import {
  fetchCreatePanLink,
  fetchDeletePanLink,
  fetchGetApp,
  fetchGetCategoryOptions,
  fetchGetPanLinks,
  fetchUpdateApp,
  fetchUpdatePanLink,
  fetchUploadFile
} from '@/service/api';

defineOptions({ name: 'ManageAppsEdit' });

const route = useRoute();
const router = useRouter();
const appId = computed(() => Number(route.params.id));
const isMobile = useMediaQuery('(max-width: 767px)');
const gridCols = computed(() => (isMobile.value ? 1 : 2));

const loading = ref(false);
const saving = ref(false);
const uploadingIcon = ref(false);
const uploadingShots = ref(false);
const categories = ref<Api.Apps.Category[]>([]);
const iconInput = ref<HTMLInputElement>();
const shotsInput = ref<HTMLInputElement>();

const form = reactive({
  name: '',
  category_id: null as number | null,
  package_name: '',
  version: '',
  download_count: 0,
  rating: 0,
  sort_order: 0,
  description: '',
  is_active: true,
  is_new: false,
  is_featured: false,
  is_top: false,
  release_date: '',
  contributor_qq: '',
  icon: '',
  screenshots: [] as string[]
});

const categoryOptions = computed(() => categories.value.map(item => ({ label: item.name, value: item.id })));

function parseScreenshots(raw: string | null): string[] {
  if (!raw) return [];

  try {
    const value = JSON.parse(raw);

    return Array.isArray(value) ? value.filter(item => typeof item === 'string') : [];
  } catch {
    return [];
  }
}

async function load() {
  const id = appId.value;

  if (!id) {
    window.$message?.error('缺少软件 ID');
    return;
  }

  loading.value = true;

  const [appRes, catRes] = await Promise.all([fetchGetApp(id), fetchGetCategoryOptions()]);

  if (!appRes.error && appRes.data) {
    const data = appRes.data;
    Object.assign(form, {
      name: data.name,
      category_id: data.category_id,
      package_name: data.package_name,
      version: data.version,
      download_count: data.download_count,
      rating: data.rating,
      sort_order: data.sort_order,
      description: data.description || '',
      is_active: data.is_active,
      is_new: data.is_new,
      is_featured: data.is_featured,
      is_top: data.is_top,
      release_date: data.release_date ? data.release_date.slice(0, 10) : '',
      contributor_qq: data.contributor_qq || '',
      icon: data.icon || '',
      screenshots: parseScreenshots(data.screenshots)
    });
  } else {
    window.$message?.error('软件不存在或加载失败');
  }

  if (!catRes.error && catRes.data) {
    categories.value = catRes.data;
  }

  loading.value = false;
  loadLinks();
}

async function upload(file: File, kind: 'icon' | 'shots') {
  if (kind === 'icon') uploadingIcon.value = true;
  else uploadingShots.value = true;

  const { data, error } = await fetchUploadFile(file);

  if (!error && data) {
    if (kind === 'icon') form.icon = data.url;
    else form.screenshots.push(data.url);
  } else {
    window.$message?.error('上传失败');
  }

  if (kind === 'icon') uploadingIcon.value = false;
  else uploadingShots.value = false;
}

async function handleIconChange(event: Event) {
  const file = (event.target as HTMLInputElement).files?.[0];
  if (file) await upload(file, 'icon');
  (event.target as HTMLInputElement).value = '';
}

async function handleShotsChange(event: Event) {
  const files = (event.target as HTMLInputElement).files;
  if (files) {
    for (const file of Array.from(files)) {
      await upload(file, 'shots');
    }
  }
  (event.target as HTMLInputElement).value = '';
}

function removeShot(index: number) {
  form.screenshots.splice(index, 1);
}

async function handleSave() {
  if (loading.value || saving.value) return;

  if (!form.name.trim()) {
    window.$message?.error('名称不能为空');
    return;
  }

  saving.value = true;

  try {
    const { error } = await fetchUpdateApp(appId.value, {
      ...form,
      screenshots: JSON.stringify(form.screenshots)
    });

    if (error) {
      window.$message?.error('保存失败');
      return;
    }

    await router.push('/manage/apps');
    window.$message?.success('保存成功');
  } finally {
    saving.value = false;
  }
}

const links = ref<Api.Apps.PanLink[]>([]);
const showLink = ref(false);
const editingLink = ref<Api.Apps.PanLink | null>(null);
const linkSaving = ref(false);
const linkForm = ref<Api.Apps.PanLinkPayload>({
  pan_type: 'uc',
  label: '',
  url: '',
  password: '',
  sort_order: 0,
  is_active: true
});

const panOptions = [
  { label: 'UC 网盘', value: 'uc' },
  { label: '百度网盘', value: 'baidu' },
  { label: '夸克网盘', value: 'quark' },
  { label: '阿里云盘', value: 'aliyun' },
  { label: '其他', value: 'other' }
];

async function loadLinks() {
  if (!appId.value) return;

  const { data } = await fetchGetPanLinks(appId.value);
  if (data) links.value = data;
}

function openLink(link: Api.Apps.PanLink | null = null) {
  editingLink.value = link;
  Object.assign(linkForm.value, {
    pan_type: link?.pan_type || 'uc',
    label: link?.label || '',
    url: link?.url || '',
    password: link?.password || '',
    sort_order: link?.sort_order ?? 0,
    is_active: link?.is_active ?? true
  });
  showLink.value = true;
}

async function saveLink() {
  if (!linkForm.value.url.trim()) {
    window.$message?.error('链接不能为空');
    return;
  }

  linkSaving.value = true;
  const { error } = editingLink.value
    ? await fetchUpdatePanLink(appId.value, editingLink.value.id, { ...linkForm.value })
    : await fetchCreatePanLink(appId.value, { ...linkForm.value });
  linkSaving.value = false;

  if (error) {
    window.$message?.error('保存失败');
    return;
  }

  window.$message?.success('保存成功');
  showLink.value = false;
  loadLinks();
}

function deleteLink(link: Api.Apps.PanLink) {
  window.$dialog?.warning({
    title: '删除网盘链接',
    content: `确定删除「${link.label || link.url}」吗？客户端下载区会立即少一个入口。`,
    positiveText: '删除',
    negativeText: '取消',
    onPositiveClick: async () => {
      const { error } = await fetchDeletePanLink(appId.value, link.id);

      if (error) {
        window.$message?.error('删除失败');
        return;
      }

      window.$message?.success('已删除');
      loadLinks();
    }
  });
}

let loadedId = 0;

function loadIfNeeded() {
  if (appId.value && appId.value !== loadedId) {
    loadedId = appId.value;
    load();
  }
}

onMounted(loadIfNeeded);
// keep-alive 复用组件时路由参数会变，重新加载
onActivated(loadIfNeeded);
</script>

<template>
  <div class="p-16px">
    <NCard title="编辑软件" :bordered="false" size="small">
      <NSpin :show="loading">
        <NForm label-placement="top" class="max-w-720px">
          <NFormItem label="名称" required>
            <NInput v-model:value="form.name" placeholder="软件名称" />
          </NFormItem>

          <NGrid :cols="gridCols" :x-gap="16">
            <NGridItem>
              <NFormItem label="分类">
                <NSelect v-model:value="form.category_id" :options="categoryOptions" placeholder="选择分类" clearable />
              </NFormItem>
            </NGridItem>
            <NGridItem>
              <NFormItem label="包名">
                <NInput v-model:value="form.package_name" placeholder="com.example.app" />
              </NFormItem>
            </NGridItem>
            <NGridItem>
              <NFormItem label="版本">
                <NInput v-model:value="form.version" placeholder="1.0.0" />
              </NFormItem>
            </NGridItem>
            <NGridItem>
              <NFormItem label="下载数">
                <NInputNumber v-model:value="form.download_count" :min="0" class="w-full" />
              </NFormItem>
            </NGridItem>
            <NGridItem>
              <NFormItem label="评分">
                <NInputNumber v-model:value="form.rating" :min="0" :max="5" :step="0.1" class="w-full" />
              </NFormItem>
            </NGridItem>
            <NGridItem>
              <NFormItem label="排序">
                <NInputNumber v-model:value="form.sort_order" class="w-full" />
              </NFormItem>
            </NGridItem>
          </NGrid>

          <NGrid :cols="gridCols" :x-gap="16">
            <NGridItem>
              <NFormItem label="发布日期">
                <NInput v-model:value="form.release_date" placeholder="YYYY-MM-DD" />
              </NFormItem>
            </NGridItem>
            <NGridItem>
              <NFormItem label="投稿人 QQ">
                <NInput v-model:value="form.contributor_qq" placeholder="QQ 号" maxlength="20" />
              </NFormItem>
            </NGridItem>
          </NGrid>

          <NFormItem label="上架">
            <NSpace>
              <NSwitch v-model:value="form.is_active" />
              <span class="op-60">上架</span>
            </NSpace>
          </NFormItem>

          <NFormItem label="标记">
            <NSpace size="large">
              <NCheckbox v-model:checked="form.is_new">新品</NCheckbox>
              <span class="text-12px op-60">按 new_until 计算，勾选后 7 天内显示</span>
              <NCheckbox v-model:checked="form.is_featured">首页推荐</NCheckbox>
              <NCheckbox v-model:checked="form.is_top">置顶</NCheckbox>
            </NSpace>
          </NFormItem>

          <NFormItem label="描述">
            <NInput v-model:value="form.description" type="textarea" :rows="4" placeholder="软件描述" />
          </NFormItem>

          <NFormItem label="图标">
            <div class="flex items-center gap-12px">
              <img v-if="form.icon" :src="form.icon" class="size-64px rd-8px object-cover" />
              <NButton :loading="uploadingIcon" @click="iconInput?.click()">上传图标</NButton>
              <input ref="iconInput" type="file" accept="image/*" class="hidden" @change="handleIconChange" />
            </div>
          </NFormItem>

          <NFormItem label="截图">
            <div>
              <div class="flex flex-wrap gap-8px">
                <div v-for="(shot, index) in form.screenshots" :key="shot" class="relative">
                  <img :src="shot" class="h-80px rd-6px object-cover" />
                  <NButton
                    size="tiny"
                    type="error"
                    class="absolute right-0 top-0"
                    @click="removeShot(index)"
                  >
                    ×
                  </NButton>
                </div>
              </div>
              <NButton class="mt-8px" :loading="uploadingShots" @click="shotsInput?.click()">上传截图</NButton>
              <input ref="shotsInput" type="file" accept="image/*" multiple class="hidden" @change="handleShotsChange" />
            </div>
          </NFormItem>

          <NDivider>网盘链接</NDivider>
          <NAlert type="info" :bordered="false" class="mb-12px">
            客户端详情页的下载入口来自这里，至少保留一条可用链接。
          </NAlert>
          <div class="mb-12px flex flex-col gap-8px">
            <div
              v-for="link in links"
              :key="link.id"
              class="flex flex-wrap items-center justify-between gap-8px rounded-8px bg-#f7f8fa p-10px dark:bg-#1f1f23"
            >
              <div class="min-w-0 flex-1">
                <div class="flex items-center gap-6px">
                  <NTag size="tiny">{{ link.pan_type }}</NTag>
                  <span class="truncate text-14px font-medium">{{ link.label || '未命名' }}</span>
                  <NTag v-if="!link.is_active" type="warning" size="tiny">停用</NTag>
                </div>
                <div class="mt-4px truncate text-12px op-60">{{ link.url }}</div>
                <div v-if="link.password" class="text-12px op-60">提取码：{{ link.password }}</div>
              </div>
              <NSpace :size="6" class="flex-shrink-0">
                <NButton size="tiny" @click="openLink(link)">编辑</NButton>
                <NButton size="tiny" type="error" ghost @click="deleteLink(link)">删除</NButton>
              </NSpace>
            </div>
            <div v-if="!links.length" class="py-8px text-12px op-60">暂无链接</div>
          </div>
          <NButton class="mb-16px" @click="openLink()">新增链接</NButton>

          <NSpace>
            <NButton type="primary" :loading="saving" :disabled="loading" @click="handleSave">保存</NButton>
            <NButton @click="router.push('/manage/apps')">取消</NButton>
          </NSpace>
        </NForm>
      </NSpin>
    </NCard>

    <NModal v-model:show="showLink" preset="card" title="网盘链接" :style="{ width: isMobile ? 'calc(100vw - 24px)' : '520px' }">
      <NForm label-placement="top">
        <NGrid :cols="gridCols" :x-gap="16">
          <NGridItem>
            <NFormItem label="类型">
              <NSelect v-model:value="linkForm.pan_type" :options="panOptions" />
            </NFormItem>
          </NGridItem>
          <NGridItem>
            <NFormItem label="标签">
              <NInput v-model:value="linkForm.label" placeholder="如 UC 网盘" maxlength="50" />
            </NFormItem>
          </NGridItem>
        </NGrid>
        <NFormItem label="链接" required>
          <NInput v-model:value="linkForm.url" placeholder="https://" />
        </NFormItem>
        <NGrid :cols="gridCols" :x-gap="16">
          <NGridItem>
            <NFormItem label="提取码">
              <NInput v-model:value="linkForm.password" maxlength="50" />
            </NFormItem>
          </NGridItem>
          <NGridItem>
            <NFormItem label="排序">
              <NInputNumber v-model:value="linkForm.sort_order" class="w-full" />
            </NFormItem>
          </NGridItem>
        </NGrid>
        <NFormItem label="启用">
          <NSwitch v-model:value="linkForm.is_active" />
        </NFormItem>
      </NForm>
      <template #footer>
        <NSpace justify="end">
          <NButton @click="showLink = false">取消</NButton>
          <NButton type="primary" :loading="linkSaving" @click="saveLink">保存</NButton>
        </NSpace>
      </template>
    </NModal>
  </div>
</template>

<style scoped></style>
