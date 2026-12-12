<script setup lang="ts">
import { computed, ref, watch } from 'vue';
import { useRoute } from 'vue-router';
import type { RouteKey } from '@elegant-router/types';
import { SimpleScrollbar } from '@sa/materials';
import { GLOBAL_SIDER_MENU_ID } from '@/constants/app';
import { useAppStore } from '@/store/modules/app';
import { useRouteStore } from '@/store/modules/route';
import { useThemeStore } from '@/store/modules/theme';
import { useRouterPush } from '@/hooks/common/router';
import { useMenu } from '../context';

defineOptions({
  name: 'VerticalMenu'
});

const route = useRoute();
const appStore = useAppStore();
const themeStore = useThemeStore();
const routeStore = useRouteStore();
const { routerPushByKeyWithMetaQuery } = useRouterPush();
const { selectedKey } = useMenu();

const inverted = computed(() => !themeStore.darkMode && themeStore.sider.inverted);

const expandedKeys = ref<string[]>([]);

function updateExpandedKeys() {
  if (appStore.siderCollapse || !selectedKey.value) {
    expandedKeys.value = [];
    return;
  }

  // 默认展开所有分组，当前页面所在分组也保持展开
  const groupKeys: string[] = [];
  const collect = (menus: App.Global.Menu[]) => {
    menus.forEach(menu => {
      if (menu.children?.length) {
        groupKeys.push(menu.key);
        collect(menu.children);
      }
    });
  };
  collect(routeStore.menus);

  const selectedPath = routeStore.getSelectedMenuKeyPath(selectedKey.value);
  expandedKeys.value = Array.from(new Set([...groupKeys, ...selectedPath]));
}

watch(
  () => [route.name, routeStore.menus],
  () => {
    updateExpandedKeys();
  },
  { immediate: true, deep: true }
);

/** 手机端点击菜单后收起抽屉，避免遮住刚打开的页面 */
function handleMenuSelect(key: string) {
  routerPushByKeyWithMetaQuery(key as RouteKey);

  if (appStore.isMobile) {
    appStore.setSiderCollapse(true);
  }
}
</script>

<template>
  <Teleport :to="`#${GLOBAL_SIDER_MENU_ID}`">
    <SimpleScrollbar>
      <NMenu
        v-model:expanded-keys="expandedKeys"
        mode="vertical"
        :value="selectedKey"
        :collapsed="appStore.siderCollapse"
        :collapsed-width="themeStore.sider.collapsedWidth"
        :collapsed-icon-size="22"
        :options="routeStore.menus"
        :inverted="inverted"
        :indent="18"
        @update:value="handleMenuSelect"
      />
    </SimpleScrollbar>
  </Teleport>
</template>

<style scoped></style>
