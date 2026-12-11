# 风铃管理后台

Vue 3 + TypeScript + Vite + Naive UI 的管理后台（由 soybean-admin 裁剪），对接 `server/` 的 Laravel API。

## 目录结构

```
src/
├── views/
│   ├── _builtin/            登录、403、404
│   └── manage/
│       ├── apps/            软件列表 + 编辑页（含上传）
│       ├── categories/      分类管理（列表 + 抽屉表单）
│       ├── banners/         轮播图（列表 + 抽屉表单）
│       └── version/         版本发布（单例表单）
├── service/
│   ├── api/                 每个域一个文件：apps.ts / content.ts / auth.ts
│   └── request/              axios 封装（token、统一响应）
├── typings/api/             全局 Api 命名空间的接口类型
├── router/
│   ├── routes/index.ts      菜单与路由（自定义，覆盖 elegant 生成结果）
│   └── elegant/             elegant-router 自动生成，不要手改
└── locales/langs/           zh-cn / en-us 文案（route.* 同时是菜单标题）
```

## 本地开发

```bash
pnpm install
pnpm dev --port 5175 --host 0.0.0.0
```

后端：`php artisan serve --host=0.0.0.0 --port=8000`。开发模式通过 vite 代理访问 `/proxy-default` → `VITE_SERVICE_BASE_URL`。

## 生产构建

```bash
pnpm build                 # 读取 .env.prod，API 基地址为相对路径 /api
rsync -az --delete dist/ root@host:/data/www/fengling-admin/
```

线上 nginx：9851 → `dist` 静态文件，`/api/` 走 FastCGI 到 Laravel，`/storage/` 指向 Laravel 的 `public/storage`。

## API 约定

- 统一响应：`{ code: number, msg: string, data: T }`，`code === 0` 为成功。
- 认证：`Authorization: Bearer <users.token>`，由 `admin.token` 中间件校验 `role=admin`。
- 列表：`?page=&pageSize=&keyword=&is_active=`，返回 `{ items, total, page, pageSize }`。
- 上传：`POST /api/admin/upload`，字段 `file`，支持图片与 apk/zip，返回 `{ url }`。
- 错误：`code` 非 0 且 `msg` 可直接展示；401 会触发前端退出登录。

## 新增一个页面

1. `src/typings/api/<domain>.d.ts`：声明 `Api.<Domain>` 的类型。
2. `src/service/api/<domain>.ts`：用 `request<T>({ url, method, params/data })` 封装接口，并在 `service/api/index.ts` 导出。
3. `src/views/manage/<domain>/index.vue`：列表（搜索/筛选/分页 + 窄屏卡片）；表单放 `modules/<domain>-form.vue`（`NDrawer`）。
4. `src/router/routes/index.ts` 的 `appRoutes` 增加路由，`meta.i18nKey` 指向 `route.<name>`。
5. `src/locales/langs/{zh-cn,en-us}.json` 增加 `route.<name>`，菜单标题即取此处。
6. 不在 `elegant/` 下手改：views 目录变化后插件会自动生成 `imports.ts`，自定义路由优先。
