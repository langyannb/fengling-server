import type { CustomRoute, ElegantConstRoute, ElegantRoute } from '@elegant-router/types';
import { layouts, views } from '../elegant/imports';
import { generatedRoutes } from '../elegant/routes';
import { transformElegantRoutesToVueRoutes } from '../elegant/transform';

/**
 * 裁剪后只有登录、403/404 和「软件管理」。
 * 软件列表压成一级菜单，避免多出 /manage 父级菜单。
 */
const appRoutes = [
  {
    name: 'manage',
    path: '/manage',
    component: 'layout.base',
    children: [
      {
        name: 'manage_apps',
        path: '/manage/apps',
        component: 'view.manage_apps',
        meta: {
          title: 'manage_apps',
          i18nKey: 'route.manage_apps',
          icon: 'mdi:apps'
        }
      },
      {
        name: 'manage_categories',
        path: '/manage/categories',
        component: 'view.manage_categories',
        meta: {
          title: 'manage_categories',
          i18nKey: 'route.manage_categories',
          icon: 'mdi:shape-outline'
        }
      },
      {
        name: 'manage_banners',
        path: '/manage/banners',
        component: 'view.manage_banners',
        meta: {
          title: 'manage_banners',
          i18nKey: 'route.manage_banners',
          icon: 'mdi:image-multiple-outline'
        }
      },
      {
        name: 'manage_version',
        path: '/manage/version',
        component: 'view.manage_version',
        meta: {
          title: 'manage_version',
          i18nKey: 'route.manage_version',
          icon: 'mdi:cellphone-arrow-up'
        }
      },
      {
        name: 'manage_apps_edit',
        path: '/manage/apps/:id/edit',
        component: 'view.manage_apps_edit',
        meta: {
          title: 'manage_apps_edit',
          i18nKey: 'route.manage_apps_edit',
          hideInMenu: true,
          activeMenu: 'manage_apps'
        }
      }
    ]
  }
] as unknown as CustomRoute[];

/** create routes when the auth route mode is static */
export function createStaticRoutes() {
  const constantRoutes: ElegantRoute[] = [];
  const authRoutes: ElegantRoute[] = [];

  generatedRoutes.forEach(item => {
    if (item.meta?.constant) {
      constantRoutes.push(item);
    }
  });

  // 用自定义的一级菜单替换生成的多级 manage 路由
  [...appRoutes, ...generatedRoutes.filter(item => !item.meta?.constant && !item.name.startsWith('manage'))].forEach(
    item => {
      authRoutes.push(item as ElegantRoute);
    }
  );

  return {
    constantRoutes,
    authRoutes
  };
}

export function getAuthVueRoutes(routes: ElegantConstRoute[]) {
  return transformElegantRoutesToVueRoutes(routes, layouts, views);
}
