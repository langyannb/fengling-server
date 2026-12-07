# 风铃分享库 (flfxk)

软件库 + 网盘推广管理系统。PHP 原生后端 + Vue 3 移动端适配的管理后台。

用户端是 Android App (com.fengling.share)，通过本系统 API 拉取软件数据；
Web 端仅为管理后台，用于维护软件/分类/网盘推广链接和查看统计。

## 在线地址
- 管理后台: http://REDACTED_SERVER_HOST:9845/
- 默认管理员: zjyzjy / (密码见部署备忘, 不写进仓库)

## 技术栈
- 后端: PHP 8 + MySQL (PDO)
- 管理后台: Vue 3 + Vite + Arco Design Vue (源码在 `admin/`, 构建走 GitHub Actions)
- 旧版后台: `admin.html` (单文件, 保留作回退)
- Web 服务器: Nginx + PHP-FPM

## 文件结构
```
├── api.php        # API 入口 (所有接口, action 参数路由)
├── config.php     # 数据库配置
├── admin/         # 管理后台源码 (Vue 3 + Arco Design Vue, Vite 构建)
├── admin.html     # 旧版单文件后台 (回退用)
└── schema.sql     # 数据库表结构 + 默认管理员
```

## API 接口
| action | 方法 | 说明 | 需登录 |
|--------|------|------|--------|
| login | POST | 登录获取 token | - |
| reset_password | POST | 邮箱验证码找回密码（改密并登出所有设备） | - |
| logout | POST | 退出 | - |
| categories | GET | 分类列表 | - |
| category_create / update / delete | POST | 分类管理 | ✅ |
| apps | GET | 软件列表 (category_id/keyword 过滤) | - |
| app_detail | GET | 软件详情 (含网盘链接) | - |
| app_create / update / delete | POST | 软件管理 | ✅ |
| link_create / link_delete | POST | 网盘推广链接管理 | ✅ |
| link_click | POST | 点击下载 (记录统计+返回URL) | - |
| stats | GET | 推广统计 | ✅ |

认证方式: `Authorization: Bearer <token>` (登录后返回)

## 部署
1. 宝塔建库: `flfxk` / `flfxk` / 密码
2. 导入 `schema.sql`
3. 站点目录放本项目文件, PHP 8.5 + Nginx
4. 数据库配置改 `config.php`
5. 客户端公开配置放 `config.json`（`api_base` / `min_app_version` / `message` / `updated_at`）。
   `config.php` 是服务端私密配置，`config.json` 是给客户端看的公开配置，两者不要混用。
   同内容也可由 Go 网关（`ws/`）的 `/config.json` 路由提供，二选一部署即可。
   App 启动时拉取，失败用本地缓存或内置默认；改 `api_base` 后 App 会清登录态要求重登。

## 球球号查询（player_query / player_report）

游戏内数据由客户端（Devour）在游戏进程里用 IL2CPP 读取后上报，服务端只做缓存与查询。

| action | 方法 | 说明 | 鉴权 |
|--------|------|------|------|
| player_query | GET/POST | 按球球号或用户名查 | - |
| player_report | POST | 客户端上报一条玩家数据 | `X-Report-Key` |
| admin_player_api_get / admin_player_api_set | GET/POST | 配置查询上游（可选） | admin token |
| admin_player_cache_set / admin_player_cache_delete | POST | 手动写入/删除 | admin token |
| admin_player_report_key_get / admin_player_report_key_set | GET/POST | 上报密钥 | admin token |

### 客户端上报字段（usercmd.RetDetailInfo）

| 输出字段 | 游戏字段（RetDetailInfo） | 类型 | 说明 |
|---|---|---|---|
| qiu_id | `_QQId` | string | 球球号 |
| username | `_Account` | string | 昵称 |
| avatar | `_NewIcon` | string | 头像文件名 |
| uid | `_Id` | uint64 | 账号 ID（每个赛季稳定，局内很有效） |
| rank | `_MaxRank` | uint | 排名 |
| level | `_Level` | uint | 当前段位等级 |
| max_level | `_MaxLevel` | uint | 最高段位等级 |
| record.play_num | `_PlayNum` | uint | 场次 |
| record.kill_num | `_KillNum` | uint | 击杀 |
| record.mvp_num | `_MvpNum` | uint | MVP |
| record.first_num | `_FirstNum` | uint | 第一名次数 |
| record.eat_num | `_EatNum` | uint | 吃掉数 |
| record.max_weight | `_MaxWeight` | uint64 | 最高体重 |
| record.follow_num / fans_num | `_FollowNum` / `_FansNum` | uint | 关注/粉丝 |

读取路径：`UINetData.get_Instance()` → `mSelfPlayerDetailInfo`（别人的资料在 `_playerDetailInfo`）。
