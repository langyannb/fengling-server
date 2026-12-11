import type { CustomRoute, ElegantConstRoute, ElegantRoute } from '@elegant-router/types';
import { layouts, views } from '../elegant/imports';
import { generatedRoutes } from '../elegant/routes';
import { transformElegantRoutesToVueRoutes } from '../elegant/transform';

/**
 * 裁剪后只有登录、403/404 和业务页。
 * 菜单通过 meta.group 在运行时分组，路由本身仍保持两级结构。
 */
const appRoutes = [
  {
    name: 'manage',
    path: '/manage',
    component: 'layout.base',
    children: [
      {
        name: 'manage_dashboard',
        path: '/manage/dashboard',
        component: 'view.manage_dashboard',
        meta: {
          title: 'manage_dashboard',
          i18nKey: 'route.manage_dashboard',
          icon: 'mdi:view-dashboard-outline'
        }
      },
      {
        name: 'manage_apps',
        path: '/manage/apps',
        component: 'view.manage_apps',
        meta: {
          title: 'manage_apps',
          i18nKey: 'route.manage_apps',
          icon: 'mdi:apps',
          group: '内容'
        }
      },
      {
        name: 'manage_categories',
        path: '/manage/categories',
        component: 'view.manage_categories',
        meta: {
          title: 'manage_categories',
          i18nKey: 'route.manage_categories',
          icon: 'mdi:shape-outline',
          group: '内容'
        }
      },
      {
        name: 'manage_banners',
        path: '/manage/banners',
        component: 'view.manage_banners',
        meta: {
          title: 'manage_banners',
          i18nKey: 'route.manage_banners',
          icon: 'mdi:image-multiple-outline',
          group: '内容'
        }
      },
      {
        name: 'manage_version',
        path: '/manage/version',
        component: 'view.manage_version',
        meta: {
          title: 'manage_version',
          i18nKey: 'route.manage_version',
          icon: 'mdi:cellphone-arrow-up',
          group: '内容'
        }
      },
      {
        name: 'manage_notice',
        path: '/manage/notice',
        component: 'view.manage_notice',
        meta: {
          title: 'manage_notice',
          i18nKey: 'route.manage_notice',
          icon: 'mdi:bullhorn-outline',
          group: '内容'
        }
      },
      {
        name: 'manage_about',
        path: '/manage/about',
        component: 'view.manage_about',
        meta: {
          title: 'manage_about',
          i18nKey: 'route.manage_about',
          icon: 'mdi:information-outline',
          group: '内容'
        }
      },
      {
        name: 'manage_contributors',
        path: '/manage/contributors',
        component: 'view.manage_contributors',
        meta: {
          title: 'manage_contributors',
          i18nKey: 'route.manage_contributors',
          icon: 'mdi:account-heart-outline',
          group: '内容'
        }
      },
      {
        name: 'manage_comments',
        path: '/manage/comments',
        component: 'view.manage_comments',
        meta: {
          title: 'manage_comments',
          i18nKey: 'route.manage_comments',
          icon: 'mdi:comment-text-outline',
          group: '内容'
        }
      },
      {
        name: 'manage_users',
        path: '/manage/users',
        component: 'view.manage_users',
        meta: {
          title: 'manage_users',
          i18nKey: 'route.manage_users',
          icon: 'mdi:account-multiple-outline',
          group: '用户与社交'
        }
      },
      {
        name: 'manage_points',
        path: '/manage/points',
        component: 'view.manage_points',
        meta: {
          title: 'manage_points',
          i18nKey: 'route.manage_points',
          icon: 'mdi:star-circle-outline',
          group: '用户与社交'
        }
      },
      {
        name: 'manage_invites',
        path: '/manage/invites',
        component: 'view.manage_invites',
        meta: {
          title: 'manage_invites',
          i18nKey: 'route.manage_invites',
          icon: 'mdi:account-plus-outline',
          group: '用户与社交'
        }
      },
      {
        name: 'manage_groups',
        path: '/manage/groups',
        component: 'view.manage_groups',
        meta: {
          title: 'manage_groups',
          i18nKey: 'route.manage_groups',
          icon: 'mdi:account-group-outline',
          group: '用户与社交'
        }
      },
      {
        name: 'manage_messages',
        path: '/manage/messages',
        component: 'view.manage_messages',
        meta: {
          title: 'manage_messages',
          i18nKey: 'route.manage_messages',
          icon: 'mdi:message-text-outline',
          group: '用户与社交'
        }
      },
      {
        name: 'manage_pms',
        path: '/manage/pms',
        component: 'view.manage_pms',
        meta: {
          title: 'manage_pms',
          i18nKey: 'route.manage_pms',
          icon: 'mdi:message-lock-outline',
          group: '用户与社交'
        }
      },
      {
        name: 'manage_lottery',
        path: '/manage/lottery',
        component: 'view.manage_lottery',
        meta: {
          title: 'manage_lottery',
          i18nKey: 'route.manage_lottery',
          icon: 'mdi:ticket-confirmation-outline',
          group: '运营'
        }
      },
      {
        name: 'manage_tasks',
        path: '/manage/tasks',
        component: 'view.manage_tasks',
        meta: {
          title: 'manage_tasks',
          i18nKey: 'route.manage_tasks',
          icon: 'mdi:clipboard-check-outline',
          group: '运营'
        }
      },
      {
        name: 'manage_products',
        path: '/manage/products',
        component: 'view.manage_products',
        meta: {
          title: 'manage_products',
          i18nKey: 'route.manage_products',
          icon: 'mdi:gift-outline',
          group: '运营'
        }
      },
      {
        name: 'manage_orders',
        path: '/manage/orders',
        component: 'view.manage_orders',
        meta: {
          title: 'manage_orders',
          i18nKey: 'route.manage_orders',
          icon: 'mdi:receipt-text-outline',
          group: '运营'
        }
      },
      {
        name: 'manage_notifications',
        path: '/manage/notifications',
        component: 'view.manage_notifications',
        meta: {
          title: 'manage_notifications',
          i18nKey: 'route.manage_notifications',
          icon: 'mdi:bell-outline',
          group: '运营'
        }
      },
      {
        name: 'manage_video',
        path: '/manage/video',
        component: 'view.manage_video',
        meta: {
          title: 'manage_video',
          i18nKey: 'route.manage_video',
          icon: 'mdi:video-outline',
          group: '运营'
        }
      },
      {
        name: 'manage_crash-reports',
        path: '/manage/crash-reports',
        component: 'view.manage_crash-reports',
        meta: {
          title: 'manage_crash-reports',
          i18nKey: 'route.manage_crash-reports',
          icon: 'mdi:bug-outline',
          group: '运营'
        }
      },
      {
        name: 'manage_harm-reports',
        path: '/manage/harm-reports',
        component: 'view.manage_harm-reports',
        meta: {
          title: 'manage_harm-reports',
          i18nKey: 'route.manage_harm-reports',
          icon: 'mdi:shield-alert-outline',
          group: '运营'
        }
      },
      {
        name: 'manage_uc',
        path: '/manage/uc',
        component: 'view.manage_uc',
        meta: {
          title: 'manage_uc',
          i18nKey: 'route.manage_uc',
          icon: 'mdi:cloud-outline',
          group: '运营'
        }
      },
      {
        name: 'manage_settings',
        path: '/manage/settings',
        component: 'view.manage_settings',
        meta: {
          title: 'manage_settings',
          i18nKey: 'route.manage_settings',
          icon: 'mdi:cog-outline',
          group: '系统'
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
