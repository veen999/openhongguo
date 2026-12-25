# openhongguo（Android 与 iOS）

本目录包含红果短剧（Hongguo）非官方 SDK 的 Android 版和 iOS 版。SDK 可以浏览短剧目录、搜索短剧，并取得分集的播放地址。

SDK 用匿名设备发送所有请求。SDK 不需要登录。

两个平台的核心都是 gomobile 编译的 Go SDK，所以行为与 Go SDK 和 Node.js SDK 相同。

> **免责声明**：本仓库的所有内容仅供学习和参考之用，禁止用于商业用途。使用前请阅读[完整的免责声明](../../README.md#免责声明)。使用本仓库的内容即表示您同意其所有条款和条件。

术语的含义见[根目录 README 的术语表](../../README.md#术语)。

## 快速上手

下面的代码搜索一部短剧，然后取得第 1 集的播放地址。

Android（Kotlin）：

```kotlin
import dev.openhongguo.OpenhongguoClient

val client = OpenhongguoClient.create(context)
val page = client.search("全球死考")
val episodes = client.listEpisodes(page.items.first().id)
val result = client.resolvePlayback(episodes.items.first().id)
result.playback.streams.forEach { println("${it.definition} ${it.url}") }
```

iOS（Swift）：

```swift
import Openhongguo

let client = try OpenhongguoClient.create()
let page = try await client.search("全球死考")
let episodes = try await client.listEpisodes(page.items[0].id)
let result = try await client.resolvePlayback(episodes.items[0].id)
for s in result.playback.streams { print(s.definition, s.url) }
```

第一次请求时，SDK 注册一台匿名设备，并保存设备档案。以后的请求都使用这台匿名设备。

## 安装

### Android

在 App 模块的构建文件中加入依赖。依赖来自 Maven Central：

```kotlin
dependencies {
    implementation("io.github.beilunyang:openhongguo:0.2.0")
}
```

kotlinx-coroutines 会随依赖一起引入。最低系统版本是 Android 5.0（API 21）。aar 已经声明网络权限，也包含混淆规则。不需要其他配置。

### iOS 和 macOS

如果要在 Xcode 中加入 Swift 包，执行以下步骤：

1. 选择 File > Add Package Dependencies。
2. 输入 `https://github.com/beilunyang/openhongguo`。
3. 选择版本规则 Up to Next Major Version，从 0.2.0 开始。
4. 把 `Openhongguo` 加入 App 的 target。

也可以在 `Package.swift` 中加入依赖：

```swift
.package(url: "https://github.com/beilunyang/openhongguo.git", from: "0.2.0")
```

Swift 包从 GitHub Release 下载 Go 编译出的 xcframework。最低系统版本是 iOS 13 和 macOS 11。

## 构建

只有在修改 SDK，或者为 React Native 和 Flutter 准备原生库时，才需要从源码构建。

构建需要以下工具：

| 平台 | 工具 |
|---|---|
| 两个平台 | Go 1.26 或更高版本（gomobile 的要求）、gomobile |
| Android | Android SDK（设置环境变量 `ANDROID_HOME`）、Android NDK、JDK 17 或更高版本 |
| iOS | Xcode |

`build.sh` 使用 `$ANDROID_HOME/ndk` 中最新的 NDK。如果要使用其他 NDK，设置环境变量 `ANDROID_NDK_HOME`。Android Studio 自带的 JBR 可以用作 JDK。

如果要构建库，执行以下步骤：

1. 安装 gomobile：

   ```sh
   go install golang.org/x/mobile/cmd/gomobile@latest
   gomobile init
   ```

2. 在本目录中运行 `build.sh`，参数选择下表中的一个：

   | 命令 | 结果 |
   |---|---|
   | `./build.sh android` | 生成 `android/build/outputs/aar/openhongguo-release.aar` |
   | `./build.sh ios` | 生成 `ios/OpenhongguoCore.xcframework` |
   | `./build.sh react-native` | 把 core 复制到 `../react-native` |
   | `./build.sh flutter` | 把 core 复制到 `../flutter` |
   | `./build.sh` | 执行以上所有构建 |

## 接口

两个平台的方法与 Node.js SDK 一一对应。

| 平台 | 方法的形式 |
|---|---|
| Kotlin | 挂起函数 |
| Swift | `async throws` |

<!-- gen:methods -->
<!-- 由 go run ./bindings/docgen 生成，请修改 sdk 的 Go 注释，不要手工修改。 -->

### 发现与搜索

| 方法 | 作用 |
|---|---|
| `discover(options)` | 加载书城的一个频道，默认是“推荐” |
| `discoverAll(options)` | 逐页遍历书城的一个频道，并去掉跨页重复的短剧 |
| `search(query, options)` | 搜索短剧，可以按真人剧、漫剧等筛选 |
| `searchAll(query, options)` | 逐页遍历搜索结果，并去掉跨页重复的短剧 |
| `suggest(prefix)` | 返回某个前缀的搜索联想词 |
| `hotSearch()` | 加载搜索页的“猜你想搜”和各个热搜榜 |
| `searchCues()` | 加载搜索框里轮播的提示词 |
| `newReleases(query)` | 加载上新日历的一页 |

### 短剧与分集

| 方法 | 作用 |
|---|---|
| `getSeries(seriesId)` | 加载一部短剧的详情 |
| `getSeriesBatch(seriesIds)` | 加载多部短剧及其分集，按请求顺序返回 |
| `getSeriesDetailV1(seriesId)` | 加载单部短剧的全量详情（multi_video_detail 无场景段版式）：返回结构与 GetSeriesBatch 的单条一致（同一解析器），但一次只查一部、响应含 video_relate_book 全量字段 |
| `listEpisodes(seriesId, options)` | 加载一部短剧的分集列表 |
| `listDanmaku(seriesId, episodeId, options)` | 加载一集的弹幕，一次一页 |
| `seasons(seriesId)` | 列出多季短剧的全部季 |
| `seriesRecommend(seriesId)` | 加载一部短剧的相关推荐 |
| `getAlbum(albumId)` | 加载一个合集（多季合集）及其各季 |
| `relatedWorks(seriesId)` | 返回一部短剧的相关作品（详情页「相关短剧」区） |
| `relatedVideo(bookId)` | 加载一部小说关联的改编短剧列表（小说→短剧方向）：GET /reading/reader/related_video/v1/，参数只有 book_id |
| `guessYouLike(seriesId)` | 返回详情页「猜你喜欢」区的一轮内容（官方线程，2026-12-08 静态反编译 classes19/20 后探针复核） |
| `resetGuessYouLike()` | 清掉 GuessYouLike 的分页会话（cell_id + 已见 series_id） |
| `upcoming(cursor)` | 加载预告榜的一页：同一 subscribe/list 接口的 tab_type 2 面板，返回远期已宣布作品（数周至数月后上线），条目形状与上新日历相同（Online 恒 false，Heat 是「N万人预约」，Note 是「预计X上线」文案，PublishAt 多数有确切时刻、少数只有月份时为零值） |

### 榜单与分类

| 方法 | 作用 |
|---|---|
| `shortRank(query)` | 加载短剧排行榜的一页，包括演员榜 |
| `shortFilterPanel(genre)` | 加载短剧筛选面板的各个选择行 |
| `shortFilter(query)` | 按条件筛选短剧，一次一页 |
| `rankRows(cellId, offset)` | 加载书城榜单的一页（经典频道的榜单入口） |
| `rankGroups()` | 列出书城榜单的类型（经典频道的各个榜单） |
| `ranking(activityId, rankListId)` | 加载一个活动榜单 |
| `categories(categoryId)` | 加载书籍分类的标签页：全部、男生、女生和默认标签页 |
| `categoryLanding(categoryId, options)` | 加载书籍分类下列表的一页，以及它的筛选面板 |

### 演员

| 方法 | 作用 |
|---|---|
| `person(userId)` | 加载一位演员或一个角色的主页 |
| `personWorks(userId, cursor)` | 加载一位演员参演的短剧，一次一页（主页上的剧作） |

### 评论与弹幕

| 方法 | 作用 |
|---|---|
| `commentList(episodeId, seriesId, options)` | 加载一集的评论与弹幕，一次一个时间窗口 |
| `commentPanelList(episodeId, seriesId, options)` | 加载一集的官方评论面板流：与 CommentList 是同一条 comment/list 路由的两种请求形状——CommentList 是弹幕形状（服务端采样、条目不带昵称头像），本方法是官方 App 评论面板的形状（comment_source=4 NovelItemComment、server_channel=18 NovelItemList、comment_type=4 NewItem、sort=1 SmartHot，business_param 带 need_count 与 req_type=video_innerflow；参数形状与枚举值 2026-11-22 反编译官方 7.4.5.16 得出） |
| `commentReplyList(commentId, episodeId, seriesId, options)` | 加载一条评论的二级回复（官方 App 点「展开 N 条回复」时的请求）；commentID 传一条二级回复的 id 再调本方法即得其下挂三级（平铺一列，互回靠 ReplyToReplyID 指认、ReplyToNickname 是被回者，二级条目的 ReplyCount 是其三级数） |
| `seriesReviews(seriesId, options)` | 加载一页剧评（整部剧维度的带分评论）：与分集评论面板是同一条 comment/list 路由的另一种请求形状——剧评页形状（group_type=Book、comment_source=NovelBookComment、server_channel= NovelPlayletCommentInnerList、comment_type=Book，参数形状 2026-12-05 匿名实测打通） |
| `seriesReviewSummary(seriesId)` | 加载详情页剧评入口行的摘要（旧版 book 剧评接口的平台原文文案与首条剧评）：Context 形如「114人点评」，是平台自己的计数口径；整页剧评走 SeriesReviews，两条流的计数口径不同是平台本身如此 |
| `seriesReviewReplies(commentId, seriesId, options)` | 加载一条剧评的二级回复（剧评页点「全部 N 条回复」展开时的请求）：专用 reply/list 路由、路径参数为父剧评 id，body 是剧评形状（comment_source=NovelBookReply=501、server_channel=34、comment_type=Book、group_id/book_id=剧 id、ref_comment_id=父剧评 id；2026-12-05 匿名实测） |

### 小说与听书

| 方法 | 作用 |
|---|---|
| `audioPlayback(bookId, itemId, toneId)` | 加载一章有声书的播放模型，形状与 ResolvePlayback 相同：各码流的地址、编码、大小 |
| `toneInfo(bookId)` | 查询一本书的音色信息：是否有可播音色，以及本书若是有声书时对应的小说 book_id |
| `chapterContent(bookId, itemId)` | 读取一章小说正文并解密 |
| `bookDetail(bookId)` | 加载一本小说的详情本体（bookapi/detail/v1/）：作者/字数/评分/首末章/关联有声书等 |
| `bookAdaptations(bookId)` | 加载一本小说的改编短剧/漫剧列表（阅读器「更多改编」）：先 GET /reading/reader/book/recommend_data_plan/v1/ ?book_id=…&source=5 取 show_type=376「关联作品」格的 video_data（现行官方路径，source=reader 即 5） |
| `bookDirectory(bookId, options)` | 加载整本章节目录（directory/all_items/v1/，need_version=true）：章节标题/字数/分卷/content_md5/version 一次下发，大书（2000+ 章约 700KB）调用方应落盘快照并带 md5 增量回传 |
| `chapterSummaries(bookId, itemIds)` | 加载目录「详细（显示摘要）」模式的章节摘要（reader/item_summary/mget/v1/）：itemIDs 任意多，内部按官方 CatalogAigcHelper 的 100 章/批串行分批（大书 2000+ 章即 20+ 请求，调用方应只在用户切到详细模式时拉并缓存结果） |
| `novelBookComments(bookId, options)` | 加载一页小说书评（ugc/novel_comment/book/v1/，详情页书评区）：条目带评分与回复预览，首页另带 ScoreCount 与平台原文案 Context |
| `novelChapterComments(bookId, itemId, options)` | 加载一页章节评论（ugc/novel_comment/item/v1/，章末评论区） |
| `novelBookCommentReplies(bookId, commentId, options)` | 加载一条书评的二级回复全量一页（ugc/novel_comment/book_detail/v1/，2026-12-25 匿名实测：《序列：吃神者》一条 reply_count=110 的书评 50/页三页取全 110/110） |
| `novelBookReplyReplies(bookId, commentId, replyId, options)` | 加载一条二级回复下挂的三级回复全量一页（ugc/reply/book_detail/v1/，reply_id=二级 id 锚点；同日实测一条 reply_cnt=117 的二级三页取全 117/117） |
| `shareInfo(options)` | 取官方分享载荷：GET /reading/user/share/info/v1/（share_type + group_id 为核） |

### 播放与设备

| 方法 | 作用 |
|---|---|
| `resolvePlayback(episodeId, options)` | 加载一集的播放模型：各清晰度的地址、编码和码率 |
| `resolvePlaybackBatch(ids)` | 批量解析多集的播放模型：官方 multi 批量形状，一次请求携带多集（mixed_video_id_map 普通短剧 key "1"，登记过 content_type 的按真实类型分桶），同一统一身份复用、不逐集注册 |
| `setSigningMode(mode)` | 切换播放取址的计算方式："local"（默认）/ "unidbg" / "frida"；未知取值按本地计算处理 |
| `setSigningModeAuto(mode)` | 是设置同步专用入口：App 把策略层自动切换的结果回写为持久化设置后，用本方法把实际生效方式镜像回 SDK（如重启后恢复） |
| `userConfirmSigningMode(mode)` | 是设置弹层「确认」的专用入口：用户亲手确认的计算方式立即成为生效方式 |
| `effectiveSigningMode()` | 返回算法策略层当前实际生效的计算方式（"local" / "unidbg" / "frida"） |
| `debugChannels(episodeId)` | runs each playback issuance channel exactly once for diagnostics and reports per-channel outcome. |
| `resetDevice()` | 是用户手动换身份入口（「我的」明确点击）：丢弃当前匿名身份并注册一台新的 TV 形状身份 |
| `identityHealth()` | 返回持久化的身份健康状态；尚无身份时返回零值 |
| `probePlaybackChannels()` | 顺序探测关键本地通道 |
| `probeSigningMode(mode)` | 快速检测一种计算方式「现在能不能取到流」：弹层检测只做快速实测，不做深度确认——深度确认（多通道复核、试用期复探）是后台判定缓存的活，不该让用户盯着弹层等（2026-11-25 链路级口径下本地检测跑满 128 秒且确认按钮被检测锁死，用户实测痛斥后改为快速口径） |
| `configSnapshot()` | 拉取上游 AB 配置并更新客户端内的生效快照（dr_scene 随即作用于后续取址） |
<!-- /gen:methods -->

多个线程可以同时使用同一个客户端。

### 类型

返回值的类型在 `Types.kt` 和 `Types.swift` 中。类型由 Go 源码生成，字段说明与 Go SDK 相同。

| 项目 | 规则 |
|---|---|
| 属性名 | JSON 字段名转为驼峰，例如 `cover_url` 转为 `coverUrl`。两个平台相同 |
| 缺省值 | 缺省的字段使用零值（空字符串、0、空列表）。只有 Go 中的指针字段可以为空，例如 `Series.novel` |
| 枚举 | `ContentType`、`SeriesStatus` 等枚举是包含整数的值类型。已知的取值是常量，例如 Kotlin 的 `ContentType.SHORT_PLAY` 和 Swift 的 `.shortPlay`。SDK 保留服务端新增的取值 |
| 查询参数 | `SearchOptions` 等查询参数的字段都可以为空。空字段不发送 |

> **注意**：Swift 的 `Stream` 类型与 Foundation 的 `Stream` 同名。如果同时导入两个模块，写 `Openhongguo.Stream`。

### 翻页

`discoverAll` 和 `searchAll` 逐部遍历带游标的列表。服务端会在不同的页中返回同一部短剧。这两个方法删除重复的短剧。

| 平台 | 返回类型 |
|---|---|
| Kotlin | `Flow` |
| Swift | `AsyncThrowingStream` |

```kotlin
client.searchAll("末世", maxPages = 3).collect { println("${it.id} ${it.title}") }
```

```swift
for try await series in client.searchAll("末世", maxPages: 3) {
    print(series.id, series.title)
}
```

### 加密分集

`resolvePlayback` 返回播放模型和内容密钥。如果分集是加密的，`playback.protected` 是真，`contentKey.key` 是内容密钥。加密方式是 cenc-aes-ctr。

如果 SDK 不能推导内容密钥，`contentKey` 为空。`contentKeyError` 给出原因。播放模型仍然正常返回。

### 取消

如果 Kotlin 的协程或 Swift 的 Task 取消，SDK 取消进行中的请求。

| 平台 | 抛出的异常 |
|---|---|
| Kotlin | `CancellationException` |
| Swift | `CancellationError` |

## 设置

`create` 的第二个参数是 `ClientOptions`。所有设置都是可选的。

| 设置 | 作用 |
|---|---|
| `apiOrigin`、`registerOrigin`、`distributionOrigin` | 接口地址。默认值与 App 相同 |
| `retryAttempts` | 可重试的失败的最多尝试次数。默认值是 3 |
| `deviceResets` | 设备被拒或播放返回空结果时，一次调用最多更换几台匿名设备。默认值是 2，0 表示关闭 |
| `device` | 新匿名设备的机型。空字段使用默认值（小米 14） |
| `logger` | 接收诊断日志的函数。日志中的 URL 已经脱敏 |

### 设备档案

设备档案的默认位置如下：

| 平台 | 默认位置 |
|---|---|
| Android | `noBackupFilesDir/openhongguo/anonymous.json` |
| iOS | `Application Support/openhongguo/anonymous.json`。目录标记为不备份 |

两个位置都不参加系统备份。所以设备档案不会通过备份复制到其他手机。

如果要指定设备档案的文件，使用以下方法：

| 平台 | 方法 |
|---|---|
| Kotlin | `OpenhongguoClient.create(file, options)` |
| Swift | `OpenhongguoClient.create(profile: url, options: options)` |

## 错误处理

| 平台 | 异常类型 |
|---|---|
| Kotlin | `OpenhongguoException` |
| Swift | `OpenhongguoError` |

两种异常都有三个属性：

| 属性 | 含义 |
|---|---|
| `code` | 错误码，例如 `RATE_LIMITED`（Swift 是 `.rateLimited`） |
| `retryable` | 重试同一请求能否成功 |
| `retryAfterMs` | 服务端建议的等待时间，单位是毫秒。0 表示没有建议 |

```kotlin
try {
    client.getSeries(seriesId)
} catch (e: OpenhongguoException) {
    if (e.code == ErrorCode.CONTENT_UNAVAILABLE) println("这部短剧已下架")
}
```

```swift
do {
    _ = try await client.getSeries(seriesId)
} catch let e as OpenhongguoError where e.code == .contentUnavailable {
    print("这部短剧已下架")
}
```

下表列出所有错误码。Kotlin 的常量名与错误码相同。Swift 的常量名是驼峰，例如 `RATE_LIMITED` 是 `.rateLimited`。

<!-- gen:errors -->
<!-- 由 go run ./bindings/docgen 生成，请修改 sdk 的 Go 注释，不要手工修改。 -->

| 错误码 | 含义 | 可重试 |
|---|---|---|
| `INVALID_OPTIONS` | 客户端的设置或调用参数无效 | 否 |
| `PROFILE_NOT_FOUND` | 还没有保存过设备档案 | 否 |
| `SIGNER_UNAVAILABLE` | 请求需要签名，而客户端没有可用的签名器，或者签名服务不可用 | 否 |
| `AUTHENTICATION_REQUIRED` | 内容需要登录才能访问，匿名客户端无法继续 | 否 |
| `NOT_PROTECTED` | 为未加密的播放模型请求了内容密钥 | 否 |
| `DRM_PROTECTED` | 分集是加密的，需要内容密钥才能解密 | 否 |
| `MANUAL_RESET_RECOMMENDED` |  | 否 |
| `REGISTRATION_BACKOFF` |  | 否 |
| `ANONYMOUS_LIMITED` | 服务端给匿名设备返回了空结果 | 否 |
| `NO_PLAYABLE_STREAM` | 服务端下发了模型但全部流都是 ByteVC2（系统/ExoPlayer 无解码器） | 否 |
| `RATE_LIMITED` | 请求太频繁，被服务端限流 | 是 |
| `TRANSPORT` | 网络请求失败 | 是 |
| `SIGNATURE_REJECTED` | 服务端拒绝了请求的签名 | 否 |
| `CONTENT_UNAVAILABLE` | 内容已下架、不存在，或当前调用方无权访问 | 否 |
| `CONTENT_LOCKED` | 章节正文在自愈后仍不可读：SDK 已单飞 force 重注册内容键并重试同章一次，仍返回 Invalid 或仍解密失败 | 否 |
| `PARAM_INVALID` | 服务端认为请求参数无效 | 否 |
| `CHALLENGE_REQUIRED` | 服务端要求验证码或其他验证，匿名客户端无法继续 | 否 |
| `DEVICE_REJECTED` | 匿名设备被服务端确定拒绝 | 否 |
| `END_OF_LIST` | 列表已经没有更多内容 | 否 |
| `ALBUM_UNAVAILABLE` | 匿名读取不到这个合集，或者这部短剧没有其他季 | 否 |
| `CANCELLED` | 调用被取消 | 否 |
<!-- /gen:errors -->

## 实现原理

| 目录 | 内容 |
|---|---|
| `core/` | gomobile 编译的 Go 包。它是一个单独的 Go 模块，因为 gomobile 要求模块依赖 `golang.org/x/mobile`。它只导出一个按名称调用的入口。参数和结果都是 JSON。结果通过回调返回，不占用调用方的线程 |
| `android/` | Kotlin 封装，是一个 Gradle 库工程 |
| `ios/` | Swift 封装，是一个 Swift 包 |
| `gen/` | 根据 Go 源码生成 `Types.kt` 和 `Types.swift` |
| `fixtureserver/` | 在本机回放 `testdata/protocol` 的样本，供测试使用 |

Go 的 `net/http` 发送请求。Go 读写设备档案。

所有语言的 SDK 共用 `bindings/internal/dispatch` 的方法表。如果要增加 SDK 方法，执行以下步骤：

1. 在 `bindings/internal/dispatch` 中注册方法。
2. 在各平台的客户端中增加对应的方法。
3. 在 `bindings/docgen/methods.go` 的 `groups` 中加入方法，然后运行 `make gen`。

库的大小主要来自 Go 运行时：

| 平台 | 大小 |
|---|---|
| Android | 每种 CPU 架构约 8 MB，aar 共约 13 MB。如果 App 按架构拆分 APK，每个 APK 只包含一份 |
| iOS | 真机部分约 9 MB |

## 开发

如果修改了 `sdk` 或 `sdk/model` 的类型，在仓库根目录重新生成类型：

```sh
go run ./bindings/mobile/gen
```

仓库根目录的 `go test ./...` 检查生成的文件是否过时。

| 命令 | 作用 |
|---|---|
| `(cd core && go test ./...)` | 测试 Go 入口。测试回放样本 |
| `./build.sh android` | 构建 aar，同时运行 Kotlin 单元测试 |
| `(cd ios && swift test)` | 在 macOS 上运行 Swift 测试。测试回放样本 |

Kotlin 的设备测试需要模拟器和样本服务。如果要运行设备测试，执行以下步骤：

1. 启动一台 Android 模拟器。
2. 在仓库根目录启动样本服务：

   ```sh
   go run ./bindings/mobile/fixtureserver -addr 127.0.0.1:8790
   ```

3. 运行设备测试：

   ```sh
   (cd android && ./gradlew connectedDebugAndroidTest)
   ```

## 许可证

本库使用 Apache License 2.0 许可证，见仓库根目录的 `LICENSE`。gomobile 生成的代码来自 Go 项目，使用 BSD 许可证。
