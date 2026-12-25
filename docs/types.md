# 类型参考

<!-- 由 go run ./bindings/docgen 生成，请修改 sdk 的 Go 注释，不要手工修改。 -->

各语言 SDK 的返回值和查询参数都用下面这些类型，类型名相同。只有 Flutter 例外：分页结果 `Page` 叫 `PagedResult`，流 `Stream` 叫 `VideoStream`。

字段名有两种写法。Go 的 JSON、Node.js 和 React Native 用下划线风格（`cover_url`）；Kotlin、Swift 和 Dart 用驼峰（`coverUrl`）。

字段缺省时取零值（空字符串、0、空列表）。类型标有“或 null”的字段例外，它们在 Go 里是指针，可以为空。

## 返回值

### Album

Album 是多季的合集，来自 /novel/player/album_detail/v1/。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `id` | `id` | string |  |
| `title` | `title` | string |  |
| `description` | `description` | string |  |
| `cover_url` | `coverUrl` | string |  |
| `cover_expires_at` | `coverExpiresAt` | 时间（RFC 3339 字符串） |  |
| `season_count` | `seasonCount` | int |  |
| `seasons` | `seasons` | [Season](#season) 列表 |  |

### BookAdaptation

BookAdaptation 是一本小说的一部改编作品（阅读器「更多改编」recommend_data_plan source=5 的 show_type=376「关联作品」格 video_data 一条）：SeriesID 可直接进短剧详情；ContentType 是上游 content_type（1004=漫剧、1/7=短剧，见 ContentType 枚举）；Score 是服务端评分原文（如 "8.3"，官方面板作推荐值展示）；PlayCount 是 play_cnt；EpisodeCount 为 0 表示预约/未上线壳。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `series_id` | `seriesId` | string |  |
| `title` | `title` | string |  |
| `cover` | `cover` | string |  |
| `content_type` | `contentType` | int |  |
| `episode_count` | `episodeCount` | int |  |
| `score` | `score` | string |  |
| `play_count` | `playCount` | int64 |  |
| `vertical` | `vertical` | bool |  |

### BookDetail

BookDetail 是一本小说的详情本体（bookapi/detail/v1/，2026-12-23 匿名实测 code=0；目录 all_items 的 book_info 同形）。TotalPrice / IsPubPay 只是展示元数据：匿名正文全通实测已证它们不拦截阅读，不得用作门控或付费墙文案依据。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `id` | `id` | string |  |
| `title` | `title` | string |  |
| `author` | `author` | string |  |
| `author_id` | `authorId` | string |  |
| `author_avatar` | `authorAvatar` | string |  |
| `abstract` | `abstract` | string |  |
| `sub_abstract` | `subAbstract` | string |  |
| `cover` | `cover` | string |  |
| `detail_cover` | `detailCover` | string |  |
| `category` | `category` | string |  |
| `complete_category` | `completeCategory` | string |  |
| `tags` | `tags` | string 列表 |  |
| `genre` | `genre` | int |  |
| `genre_type` | `genreType` | int |  |
| `gender` | `gender` | int |  |
| `creation_status` | `creationStatus` | int | CreationStatus / UpdateStatus / Status 原样透传上游状态码（creation_status / update_status / status），语义随书型而变，调用方不要写死枚举文案之外的逻辑。 |
| `update_status` | `updateStatus` | int |  |
| `status` | `status` | int |  |
| `serial_count` | `serialCount` | int |  |
| `chapter_number` | `chapterNumber` | int |  |
| `word_number` | `wordNumber` | int64 |  |
| `read_count` | `readCount` | int64 |  |
| `read_count_all` | `readCountAll` | int64 |  |
| `read_count_text` | `readCountText` | string | ReadCountText / SubInfo 是上游原文案（如「1680人在读」）。 |
| `sub_info` | `subInfo` | string |  |
| `score` | `score` | float |  |
| `score_text` | `scoreText` | string |  |
| `first_chapter_item_id` | `firstChapterItemId` | string | FirstChapterItemID / LastChapterItemID 是首末章 item_id，标题原样（禁止用序号合成「第N章」）。 |
| `first_chapter_title` | `firstChapterTitle` | string |  |
| `last_chapter_item_id` | `lastChapterItemId` | string |  |
| `last_chapter_title` | `lastChapterTitle` | string |  |
| `last_chapter_update_time` | `lastChapterUpdateTime` | int64 | LastChapterUpdateTime 是 last_chapter_update_time（Unix 秒）。 |
| `keep_publish_days` | `keepPublishDays` | int | KeepPublishDays / LastPublishTime 是 keep_publish_days / last_publish_time：官方目录头行「连载至N章 · 连续更新N天」的入参（TabCatalogFragment 传 isSerial/lastPublishTime/ keepPublishDays/serialCount，2026-12-26 匿名实测连载书 keep_publish_days=1018、完结书为 0 且无 keep_update_days）。CreationStatus 语义：0=已完结、1=连载中、4=停更（BookCreationStatus 枚举），isSerial 含停更与未知值。 |
| `last_publish_time` | `lastPublishTime` | int64 |  |
| `related_audio_book_id` | `relatedAudioBookId` | string | RelatedAudioBookID 是 related_audio_book_id（"0"/空 = 无独立有声书；真人主播挂在该 id 下，见 ToneInfo）。 |
| `tts_status` | `ttsStatus` | int |  |
| `tones` | `tones` | int 列表 | Tones 是 tones 字段拆出的 TTS 音色 id（详情面口径，完整音色表走 ToneInfo）。 |
| `total_price` | `totalPrice` | int64 |  |
| `is_pub_pay` | `isPubPay` | bool |  |
| `publisher` | `publisher` | string |  |
| `isbn` | `isbn` | string |  |
| `roles` | `roles` | string 列表 |  |

### BookDirectory

BookDirectory 是 directory/all_items/v1/ 的结果：整本目录一次下发。带 md5 回传（BookDirectoryOptions）时，命中的段服务端不再下发：ItemListHit 为真时 Chapters 为空、CatalogHit 为真时 Volumes 为空，调用方应保留本地快照；BookInfo 段实测不命中（计数易变），Book 恒有值。三个 MD5 是本次 field_cache_status 给出的新值，落盘后下次回传；注意命中段不回 md5（为空），此时保留旧值，且 item 段 md5 实测在两个值间交替，偶发不命中属正常、以返回的章节为准刷新快照即可（2026-12-23 实测）。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `book` | `book` | [BookDetail](#bookdetail) 或 null |  |
| `chapters` | `chapters` | [Chapter](#chapter) 列表 |  |
| `volumes` | `volumes` | [BookVolume](#bookvolume) 列表 |  |
| `book_info_md5` | `bookInfoMd5` | string |  |
| `catalog_md5` | `catalogMd5` | string |  |
| `item_list_md5` | `itemListMd5` | string |  |
| `book_info_hit` | `bookInfoHit` | bool |  |
| `catalog_hit` | `catalogHit` | bool |  |
| `item_list_hit` | `itemListHit` | bool |  |

### BookVolume

BookVolume 是目录分卷（catalog_data 一条，出版书有、网文为 null）。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `catalog_id` | `catalogId` | string |  |
| `title` | `title` | string |  |
| `item_ids` | `itemIds` | string 列表 |  |

### CategoryPage

CategoryPage 是一个分类落地页及其筛选项。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `category_id` | `categoryId` | string |  |
| `category_name` | `categoryName` | string |  |
| `description` | `description` | string |  |
| `filters` | `filters` | [FilterGroup](#filtergroup) 列表 |  |
| `tabs` | `tabs` | [FilterOption](#filteroption) 列表 | Tabs 是受众标签页（全部、男生、女生），每个 Value 是标签页类型编号；DefaultTab 是页面打开时所在的标签页类型。 |
| `default_tab` | `defaultTab` | int |  |
| `items` | `items` | [SeriesSummary](#seriessummary) 列表 |  |
| `has_more` | `hasMore` | bool |  |
| `next_offset` | `nextOffset` | int | NextOffset 是下一页的偏移量，即 LandingOptions.Cursor 的值。 |

### Chapter

Chapter 是目录里的一章（directory/all_items 的 item_data_list 一条）。Title 原样展示，禁止用列表序号合成「第N章」（书内编号与位置经常不一致，2026-12-20 探针实证）。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `item_id` | `itemId` | string |  |
| `title` | `title` | string |  |
| `volume_name` | `volumeName` | string |  |
| `word_number` | `wordNumber` | int |  |
| `content_md5` | `contentMd5` | string | ContentMD5 / Version 是正文缓存失效键：任一变化才需重拉正文。Version 同时是段评 idea/list 的 item_version 必填参数（不带回 101003，2026-12-23 实测）。 |
| `version` | `version` | string |  |
| `first_pass_time` | `firstPassTime` | int64 | FirstPassTime 是 first_pass_time（Unix 秒）。 |
| `chapter_type` | `chapterType` | int |  |
| `need_unlock` | `needUnlock` | bool | NeedUnlock 只是信息角标：need_unlock 章匿名正文可读已实证，不得据此禁用点击或显示付费墙。 |
| `is_review` | `isReview` | bool |  |

### ChapterContent

ChapterContent 是一章小说的正文，已经解密并解压。HTML 是服务端给的章节 HTML（<article> 包裹，段落是 <blk> 元素），Paragraphs 是从中按顺序抽出的纯文本段落，供不想解析 HTML 的调用方直接排版。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `book_id` | `bookId` | string |  |
| `item_id` | `itemId` | string |  |
| `title` | `title` | string |  |
| `html` | `html` | string |  |
| `paragraphs` | `paragraphs` | string 列表 |  |
| `crypt_status` | `cryptStatus` | int | CryptStatus 是 reader/full 的 crypt_status：0 正常加密下发，2 表示内容键未注册/绑定失效（正文为 "Invalid"，SDK 已自愈重注册重试后才返回成功；成功结果里通常为 0）。 |
| `compress_status` | `compressStatus` | int | CompressStatus 是 compress_status（压缩形态标记，原样透传）。 |
| `free_para_count` | `freeParaCount` | int | FreeParaCount / ParaCount 是 free_para_nums / paragraphs_num：免费段数小于总段数是试读截断的防御信号（匿名实测恒相等，不得据此预设付费墙文案）。 |
| `para_count` | `paraCount` | int |  |
| `key_version` | `keyVersion` | int | KeyVersion 是 key_version（内容键版本，原样透传）。 |
| `author_speak` | `authorSpeak` | string | AuthorSpeak 是正文内嵌的作者有话说（author_speak），独立端点 ugc/item/author/speak 匿名恒空，只用这份。 |
| `prev_item_id` | `prevItemId` | string | PrevItemID / NextItemID 是 novel_data 的 pre_item_id / next_item_id（翻章校验；目录顺序仍以 BookDirectory 为准）。 |
| `next_item_id` | `nextItemId` | string |  |
| `order` | `order` | int | Order / RealChapterOrder 是 novel_data 的 order / real_chapter_order（书内章节序，非列表位置）。 |
| `real_chapter_order` | `realChapterOrder` | int |  |
| `progress_rate` | `progressRate` | float |  |

### ChapterSummary

ChapterSummary 是目录「详细（显示摘要）」模式的一章摘要（reader/item_summary/mget/v1/ 的 summary_item_data 一条，官方 CatalogAigcHelper 以 100 章/批拉取；2026-12-26 匿名实测 code=0、每章约 300 字、返回顺序与请求顺序无关、按 ItemID 对齐）。IsReview 为真时官方不展示该摘要（审核中），调用方应同样隐藏。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `item_id` | `itemId` | string |  |
| `summary` | `summary` | string |  |
| `is_review` | `isReview` | bool |  |

### CommentImage

CommentImage 是评论/剧评/书评里的一张附图（表情包贴纸或配图，官方 SaaSComment 的 image_data）：URL 是列表展示用的缩略图（commentapi 的 image_data_list.image_data[].web_uri，300 宽；小说 ugc 的 image_data[].web_uri / image_url[] 同口径），FullURL 是点开看大图的原图（expand_web_url / expand_image_url[]，缺失时与 URL 相同）。两者都是带签名的 .heic 链接（有过期时间），Width/Height 是原图尺寸，服务端给了才填（小说 ugc 实测为 0）。纯贴纸评论正文为空、只有 Images，调用方不能按 Text 为空丢弃整条。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `url` | `url` | string |  |
| `full_url` | `fullUrl` | string |  |
| `width` | `width` | int |  |
| `height` | `height` | int |  |

### CommentItem

CommentItem 是评论/弹幕一体流（comment_type 20）里的一条。Text 是正文，OffsetMs 是它在分集时间轴上的毫秒位置（弹幕形态），DiggCount 是点赞数（评论形态按它降序排列）。上游不下发昵称和头像，只有 UserID；显示名由调用方按需生成（例如「剧友」加 UserID 后 4 位）。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `text` | `text` | string |  |
| `user_id` | `userId` | string |  |
| `digg_count` | `diggCount` | int64 |  |
| `offset_ms` | `offsetMs` | int64 |  |

### CommentPage

CommentPage 是 comment/list 的一个时间窗口。Cursor 是服务端给出的同窗口续页游标；NextStartMs 是下一窗口的起始毫秒，调用方把它和 Cursor 一起传回 CommentOptions 即可继续翻页。ReportedCount 是服务端在游标里自报的弹幕总数，匿名身份实际下发的条数可能少于它；游标里没有这个数时为 0。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `items` | `items` | [CommentItem](#commentitem) 列表 |  |
| `cursor` | `cursor` | string |  |
| `next_start_ms` | `nextStartMs` | int64 |  |
| `has_more` | `hasMore` | bool |  |
| `reported_count` | `reportedCount` | int |  |

### CommentPanelItem

CommentPanelItem 是官方评论面板流里的一条评论：带评论 id、作者昵称与头像、点赞数、回复数与发布时间（CreateTimestamp，Unix 秒，UI 据此做相对时间分档）。与 CommentItem（弹幕流派生，无昵称/头像、服务端采样）是两条不同的流，见 Client.CommentPanelList。回复流条目（CommentReplyList / SeriesReviewReplies）另带被回指认：ReplyToCommentID 是根评论 id，ReplyToReplyID 是被回的具体回复 id（二级为空、三级非空，三级之间互回也平铺在同一三级列表），ReplyToUserID/ReplyToNickname 是被回者（reply_to_user_info，二级为空对象故为空串）。ReplyCount 是该条下挂的下一层回复数，>0 时可用本条 id 再调一次回复流取三级（见 SeriesReviewReplies）。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `id` | `id` | string |  |
| `text` | `text` | string |  |
| `user_id` | `userId` | string |  |
| `nickname` | `nickname` | string |  |
| `avatar` | `avatar` | string |  |
| `digg_count` | `diggCount` | int64 |  |
| `reply_count` | `replyCount` | int64 |  |
| `create_timestamp` | `createTimestamp` | int64 |  |
| `offset_ms` | `offsetMs` | int64 |  |
| `reply_to_comment_id` | `replyToCommentId` | string |  |
| `reply_to_reply_id` | `replyToReplyId` | string |  |
| `reply_to_user_id` | `replyToUserId` | string |  |
| `reply_to_nickname` | `replyToNickname` | string |  |
| `images` | `images` | [CommentImage](#commentimage) 列表 | Images 是附图/表情包贴纸（common.content.image_data_list），纯贴纸评论 Text 为空、只有这一项。 |

### CommentPanelPage

CommentPanelPage 是评论面板流的一页。Cursor 传回 PanelCommentOptions 继续翻页，HasMore 为假即到底。Total 是 need_count 请求回的评论总数，服务端未给时为 0。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `items` | `items` | [CommentPanelItem](#commentpanelitem) 列表 |  |
| `cursor` | `cursor` | string |  |
| `has_more` | `hasMore` | bool |  |
| `total` | `total` | int |  |

### ContentKey

ContentKey 是受保护播放模型的 CENC（cenc-aes-ctr）内容密钥，由 sdk.ContentKey 还原。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `key` | `key` | string | Hex 是 16 字节 AES 密钥的小写十六进制形式，即 ffmpeg 的 -decryption_key 和播放器的 ClearKey 配置接受的形式。 |
| `version` | `version` | string | Version 是播放器在密钥旁读取的方案标记。 |

### ContentType

ContentType 是视频的 content_type，取自 com.dragon.read.rpc.model.VideoContentType。官方 App 的枚举混用小数值和从 1000 起的一段数值；这里两者都复现。

取值是 int，已知的取值如下。服务端新增的取值也会原样保留。

| 常量 | 值 | 说明 |
|---|---|---|
| `ContentUnknown` | `0` |  |
| `ContentShortSeries` | `1` | 真人短剧 |
| `ContentScenePlay` | `2` | 场景剧 |
| `ContentExpertRecommend` | `3` | 专家荐书 |
| `ContentPPTRecommend` | `4` | PPT 荐书 |
| `ContentMovie` | `5` | 电影 |
| `ContentTelePlay` | `6` | 电视剧 |
| `ContentShortPlay` | `7` | 短剧 |
| `ContentDropMaterial` | `1000` | 投放素材 |
| `ContentPUGC` | `1001` | PUGC |
| `ContentUnrealShortPlay` | `1002` | 虚拍短剧 |
| `ContentAlbum` | `1003` | 合集 |
| `ContentMotionComic` | `1004` | 漫剧（动态漫） |

### Danmaku

Danmaku 是一条弹幕。它不带发送者的身份。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `id` | `id` | string |  |
| `text` | `text` | string |  |
| `offset_ms` | `offsetMs` | int64 | OffsetMS 是弹幕在分集里出现的时间，单位毫秒。 |
| `created_at` | `createdAt` | 时间（RFC 3339 字符串） | CreatedAt 是发送时间。 |
| `likes` | `likes` | int64 | Likes 是点赞数；PlusOnes 是其他观众跟发 "+1" 的次数。 |
| `plus_ones` | `plusOnes` | int64 |  |

### DanmakuPage

DanmakuPage 是一集弹幕的一页：服务端按播放时间划出的一段（2026-11-11 实测为 30 秒）。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `items` | `items` | [Danmaku](#danmaku) 列表 | Items 按出现时间排序。这一段没有弹幕时为空，但 HasMore 仍可能为真。 |
| `start_ms` | `startMs` | int64 | StartMS 和 EndMS 是这一页覆盖的播放时间，单位毫秒。 |
| `end_ms` | `endMs` | int64 |  |
| `total` | `total` | int64 | Total 是服务端统计的本集弹幕总数，服务端给出时才有（有些设备拿不到）。服务端只下发其中精选的一部分，所以它通常远大于能取到的条数。 |
| `has_more` | `hasMore` | bool |  |
| `cursor` | `cursor` | string |  |

### Device

Device 是匿名身份出示的手机。注册请求体、每个请求的设备参数和 User-Agent 都描述它，所以一个设备 id 始终对应一个机型。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `brand` | `brand` | string | Brand 是 device_brand，也是制造商（"Xiaomi"）；Model 是机型代号，作为 device_type、device_model 发送，也写进 User-Agent（"23127PN0CC"）。 |
| `model` | `model` | string |  |
| `os_version` | `osVersion` | string | OSVersion 是 Android 版本（"14"），OSAPI 是其 API 级别（34），Build 是 User-Agent 携带的构建 id（"UKQ1.230804.001"）。 |
| `os_api` | `osApi` | int |  |
| `build` | `build` | string |  |
| `resolution` | `resolution` | string | Resolution 是 "height*width"，单位是像素；DPI 是屏幕密度，单位是每英寸点数。 |
| `dpi` | `dpi` | int |  |
| `pad` | `pad` | bool | Pad 让设备以平板身份出现（dragon_device_type=pad）。 |
| `channel` | `channel` | string | Channel 是 App 构建上报的分发渠道（"xiaomi_8662_64" 来自小米应用商店）。 |

### Episode

Episode 是一个公开列出的分集。Number 对调用方从 1 开始。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `id` | `id` | string |  |
| `series_id` | `seriesId` | string |  |
| `number` | `number` | int |  |
| `title` | `title` | string |  |
| `duration_ms` | `durationMs` | int64 |  |
| `playable` | `playable` | bool | 服务端禁止播放该分集时，Playable 为 false（video_list[].disable_play）。 |
| `vertical` | `vertical` | bool | Vertical 标记竖屏画幅的分集。 |
| `is_new` | `isNew` | bool | IsNew 标记本次更新中发布的分集。 |
| `cover_url` | `coverUrl` | string | CoverURL 是分集剧照；CoverExpiresAt 是它的签名过期时间。 |
| `cover_expires_at` | `coverExpiresAt` | 时间（RFC 3339 字符串） |  |
| `content_type` | `contentType` | [ContentType](#contenttype) | ContentType 与 Series.ContentType 是同一枚举。 |
| `comment_count` | `commentCount` | int64 | CommentCount 和 DiggCount 是分集的计数。 |
| `digg_count` | `diggCount` | int64 |  |

### FilterGroup

FilterGroup 是一个筛选维度（状态、排序、子分类、篇幅）。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `key` | `key` | string | Key 是该组设置的查询参数，例如 sort_by。 |
| `options` | `options` | [FilterOption](#filteroption) 列表 |  |

### FilterOption

FilterOption 是分类页上的一个可选值。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `name` | `name` | string | Name 是显示的标签；Value 是查询选中它时发送的值。 |
| `value` | `value` | string |  |

### FilterRow

FilterRow 是短剧筛选页的一个选择行。Key 是该行的 select_items 键（genre、category_dim_theme、category_dim_role、category_dim_epoch、sort、gender、online_time、creation_status）；选项的 Value 是查询所选的值。有哪些行取决于 genre。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `key` | `key` | string |  |
| `name` | `name` | string |  |
| `options` | `options` | [FilterOption](#filteroption) 列表 |  |

### GuessDrama

GuessDrama 是 506 里 507 子 cell 的一部短剧。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `series_id` | `seriesId` | string |  |
| `title` | `title` | string |  |
| `cover` | `cover` | string | Cover 是 507 下发的 .heic 封面（带签名的 fqnovelpic 链接，有过期时间）。 |
| `rec_text` | `recText` | string | RecText 是服务端原样下发的热度文案，如「7368万热度」，直接展示。 |
| `score` | `score` | string |  |
| `episode_count` | `episodeCount` | int | EpisodeCount 是集数；0 表示待上线（与 content_type=1007 同义）。 |
| `tags` | `tags` | string 列表 | Tags 是 category_schema 拆出的标签，App 取前 3 个展示。 |
| `content_type` | `contentType` | int | ContentType 是 507 的内容类型：1 真人剧、1004 漫剧、1007 待上线。 |
| `vertical` | `vertical` | bool | Vertical 是竖屏剧：封面高比 3:4；横屏剧封面宽比 4:3。 |
| `upcoming` | `upcoming` | bool | Upcoming 是待上线（集数为 0 或 content_type=1007）。 |
| `fallback_cover` | `fallbackCover` | string | FallbackCover 是批量详情取到的 JPEG 封面：.heic 在真机上解不出来时兜底用。 |

### GuessImage

GuessImage 是图文帖的一张配图（img-list 的 datas[] 一项）。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `url` | `url` | string | URL 是配图地址（datas[].web_url，签名的 .heic）。 |
| `fallback_url` | `fallbackUrl` | string | FallbackURL 是同一张图的 datas[].web_uri（未签名 TOS 对象键），.heic 解不出来时兜底用，空表示没有。 |
| `width` | `width` | int | Width/Height 是原图尺寸（datas[].width/height，接口给了才填）。 |
| `height` | `height` | int |  |

### GuessMember

GuessMember 是帖子里的一部剧。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `series_id` | `seriesId` | string |  |
| `title` | `title` | string |  |
| `episode_count` | `episodeCount` | int | EpisodeCount 是集数。 |
| `cover` | `cover` | string | Cover 是批量详情取到的封面（JPEG）。 |
| `heat` | `heat` | int64 | Heat 是详情里的原始热度分（批量详情给了才填）。 |
| `category` | `category` | string | Category 是分类副标题（批量详情 secondary_infos 中 data_type=3 的前两项以「·」连接，如「奇幻·系统」）；待上线成员常为空。 |

### GuessPost

GuessPost 是 plan 首屏 506 格里的一篇 557 图文帖（post_type=22）：标题、正文（按 skeleton 顺序）、配图、帖子里的剧。作者、点赞数、评论数接口里没有，不造假、不展示。504 剧单广场帖（cell/change 展开的全局池）不再经此返回。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `post_id` | `postId` | string |  |
| `title` | `title` | string |  |
| `cover` | `cover` | string | Cover 是帖子的第一张 img-list 配图（.heic），剧单卡的封面就用它。 |
| `fallback_cover` | `fallbackCover` | string | FallbackCover 是同一张配图的未签名 bytedance 原图链接（datas[0].web_uri）：.heic 在真机上解不出来时兜底用，空表示没有。 |
| `images` | `images` | [GuessImage](#guessimage) 列表 | Images 是帖子全部配图，按 img-list 的 datas[] 原序；详情页轮播用。实测一篇帖子一个 img-list 素材、datas[] 1–12 张，尺寸在每项的 width/height（素材顶层恒为 0）。Cover/FallbackCover 即 Images[0]。 |
| `segments` | `segments` | [GuessSegment](#guesssegment) 列表 | Segments 是正文段落，按 skeleton 里的出现顺序：文字段与配图交错。img-list 在此按 datas[] 展开成逐张 image 段，与 Images 同序。 |
| `members` | `members` | [GuessMember](#guessmember) 列表 | Members 是帖子里的剧（series_card_id 批量换详情后），按帖子里的出现顺序。 |

### GuessSegment

GuessSegment 是帖子正文的一段：文字或配图。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `kind` | `kind` | string | Kind 是段落类型："text" 文字、"image" 配图。 |
| `parts` | `parts` | [GuessTextPart](#guesstextpart) 列表 | Parts 是文字段的片段：普通文字与 #话题交错，话题段橙色显示。 |
| `url` | `url` | string | URL 是配图的地址（img-list 的 web_url，.heic）。FallbackURL 是同一张配图的未签名原图链接（datas[0].web_uri），.heic 解不出来时兜底用。Width/Height 是原图尺寸（接口给了才填，供 App 按比例排版）。 |
| `fallback_url` | `fallbackUrl` | string |  |
| `width` | `width` | int |  |
| `height` | `height` | int |  |

### GuessTextPart

GuessTextPart 是文字段里的一个片段。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `text` | `text` | string |  |
| `topic` | `topic` | bool | Topic 是 #话题：橙色显示，v1 不做点开动作。 |

### GuessYouLike

GuessYouLike 是详情页「猜你喜欢」区的一轮取回：plan（from= detail_page_more_related + extra_params）取 506 格（507 短剧与 557 图文帖混排），首轮再 cell/change 按官方 offset/session 线程拉一轮；续拉只走 cell/change 线程推进，has_more=false 即停。Posts 只在首轮出现（plan 首屏的 557，整会话只拉一次，不重复请求）；Dramas 是首轮 plan 的 507（按原序在前）加本轮 cell/change 新出的 507。Order 是首轮混排顺序："d:<series_id>" 短剧、"p:<post_id>" 图文帖，按 plan 的 506 cell_data 原序，其后追加本轮 cell/change 新出的短剧；续拉轮次为空。推荐位每次轮换，不缓存。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `dramas` | `dramas` | [GuessDrama](#guessdrama) 列表 |  |
| `posts` | `posts` | [GuessPost](#guesspost) 列表 |  |
| `has_more` | `hasMore` | bool | HasMore 是本轮之后服务端是否还有续拉内容（cell/change 的 has_more；首轮 plan 格 has_more=false 但扩池续拉仍有内容时也为 true）。App 以它判耗尽，不能只看本轮有没有新短剧：offset 前进的轮次可能整轮是已见/帖子，0 新不等于池尽。 |
| `order` | `order` | string 列表 | Order 是首轮混排顺序（见上）；续拉轮次为空。 |

### HotBoard

HotBoard 是一个热榜。作品榜（短剧热搜榜、漫剧热搜榜、短剧新剧榜）填充 Items；热点话题榜填充 Topics。出现哪些榜单因调用而异。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `name` | `name` | string |  |
| `items` | `items` | [HotItem](#hotitem) 列表 |  |
| `topics` | `topics` | [HotTopic](#hottopic) 列表 |  |

### HotItem

HotItem 是热榜上的一部作品，按榜单顺序排列。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `position` | `position` | int | Position 是在榜单上的名次，从 1 开始。 |
| `series_id` | `seriesId` | string |  |
| `title` | `title` | string |  |
| `cover_url` | `coverUrl` | string |  |
| `cover_expires_at` | `coverExpiresAt` | 时间（RFC 3339 字符串） |  |
| `episode_count` | `episodeCount` | int |  |
| `content_type` | `contentType` | [ContentType](#contenttype) |  |
| `search_score` | `searchScore` | string | SearchScore 是榜单自己的数值（"355万热搜值"，有时带 "·第1季"）；Heat 是作品的总热度（"4102万热度"）。 |
| `heat` | `heat` | string |  |
| `tag` | `tag` | string | Tag 是角标，例如新剧。 |

### HotSearch

HotSearch 是查询前的搜索页：猜你想搜一行，以及其下的热榜。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `guesses` | `guesses` | [HotItem](#hotitem) 列表 |  |
| `boards` | `boards` | [HotBoard](#hotboard) 列表 |  |

### HotTopic

HotTopic 是热点话题榜的一项。Query 是它打开的搜索。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `id` | `id` | string |  |
| `title` | `title` | string |  |
| `query` | `query` | string |  |
| `heat` | `heat` | string |  |

### InfoKind

InfoKind 是 secondary_infos[].data_type，取自 com.dragon.read.rpc.model.SecondaryInfoDataType。

取值是 int，已知的取值如下。服务端新增的取值也会原样保留。

| 常量 | 值 | 说明 |
|---|---|---|
| `InfoSeasonOrder` | `0` | InfoSeasonOrder 是 "第 N 季" 那一行（实测值为 0）。 |
| `InfoRecommendReason` | `1` | InfoRecommendReason 是推荐理由。 |
| `InfoRankScore` | `2` | InfoRankScore 是榜单名次。 |
| `InfoCategory` | `3` | InfoCategory 是分类标签，例如 "末世"（实测值为 3）。 |
| `InfoScore` | `4` | InfoScore 是用户评分。 |
| `InfoAuthorName` | `8` | InfoAuthorName 是作者名。 |
| `InfoTags` | `9` | InfoTags 是标签列表。 |
| `InfoCreationStatus` | `11` | InfoCreationStatus 是连载中或已完结的说明。 |
| `InfoTwoActors` | `33` | InfoTwoActors 是演员行 "演员·A B"（实测值为 33）。 |
| `InfoPlotTag` | `40` | InfoPlotTag 是剧情标签。 |

### InfoRow

InfoRow 是 secondary_infos 的一项：详情页上带标签的一行。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `kind` | `kind` | [InfoKind](#infokind) |  |
| `text` | `text` | string |  |
| `schema` | `schema` | string | Schema 是该行打开的应用内链接（如果有）。 |

### NewRelease

NewRelease 是上新日历中的一部作品：已上线（Online），或已预告在 PublishAt 上线。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `series_id` | `seriesId` | string |  |
| `title` | `title` | string |  |
| `description` | `description` | string |  |
| `cover_url` | `coverUrl` | string |  |
| `cover_expires_at` | `coverExpiresAt` | 时间（RFC 3339 字符串） |  |
| `episode_count` | `episodeCount` | int |  |
| `online` | `online` | bool | 作品已上线时 Online 为 true；PublishAt 是预告作品的上线时间。 |
| `publish_at` | `publishAt` | 时间（RFC 3339 字符串） |  |
| `categories` | `categories` | string 列表 |  |
| `heat` | `heat` | string | 已上线的作品 Heat 形如 "378万热度"，预告作品形如 "159.7万人预约"；Note 是预告文案（"预计10月26日上线"）。 |
| `note` | `note` | string |  |
| `platform` | `platform` | int | Platform 是上游 video_platform：0=小说/有声书，1/2/3/4/5/1024=视频；只有带 subscribe_data 的条目才有值，无该行时为 -1（未知）。 |
| `content_type` | `contentType` | int | ContentType 是上游 content_type：1=真人短剧，1004=漫剧。 |
| `book_exist` | `bookExist` | bool | BookExist 表示该条目同时存在书籍形态（多为有声书/小说信号）。 |

### NewReleasePage

NewReleasePage 是上新日历中的一天。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `date` | `date` | string | Date 是本次返回的日期（YYYYMMDD）；Dates 是日历提供的日期，即今天前后各一周。 |
| `dates` | `dates` | string 列表 |  |
| `items` | `items` | [NewRelease](#newrelease) 列表 |  |
| `has_more` | `hasMore` | bool |  |
| `cursor` | `cursor` | string |  |

### Novel

Novel 是短剧改编自的小说。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `book_id` | `bookId` | string |  |
| `title` | `title` | string | Title 是小说本身的名称；ShortTitle 是它与短剧共用的名称。 |
| `short_title` | `shortTitle` | string |  |
| `status` | `status` | [NovelStatus](#novelstatus) |  |
| `tags` | `tags` | string 列表 |  |
| `reads` | `reads` | int64 |  |
| `cover_url` | `coverUrl` | string |  |
| `cover_expires_at` | `coverExpiresAt` | 时间（RFC 3339 字符串） |  |
| `show_at_episode` | `showAtEpisode` | int | ShowAtEpisode 是播放器推荐该小说时所在的集数。 |

### NovelComment

NovelComment 是小说书评/章评一条（ugc/novel_comment/{book,item}/v1/，2026-12-20 + 2026-12-23 匿名实测 code=0）。与短剧剧评（SeriesReviews，commentapi 体系）是两套，勿混计数口径。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `id` | `id` | string |  |
| `group_id` | `groupId` | string |  |
| `book_id` | `bookId` | string |  |
| `item_id` | `itemId` | string |  |
| `text` | `text` | string |  |
| `score` | `score` | float |  |
| `digg_count` | `diggCount` | int64 |  |
| `reply_count` | `replyCount` | int64 |  |
| `create_timestamp` | `createTimestamp` | int64 |  |
| `user_id` | `userId` | string |  |
| `user_name` | `userName` | string |  |
| `user_avatar` | `userAvatar` | string |  |
| `level` | `level` | int |  |
| `service_id` | `serviceId` | int |  |
| `replies` | `replies` | [NovelCommentReply](#novelcommentreply) 列表 |  |
| `images` | `images` | [CommentImage](#commentimage) 列表 | Images 是附图/表情包贴纸（条目顶层 image_data，另有平行的 image_url/expand_image_url 数组，2026-12-25 样本实测）。 |

### NovelCommentPage

NovelCommentPage 是书评/章评一页。翻页把 NextOffset 填回 NovelCommentOptions.Offset；HasMore 为假即到底。ScoreCount / Context 只在书评首页有（score_cnt 与平台原文案）。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `items` | `items` | [NovelComment](#novelcomment) 列表 |  |
| `total` | `total` | int64 |  |
| `score_count` | `scoreCount` | int64 |  |
| `has_more` | `hasMore` | bool |  |
| `next_offset` | `nextOffset` | int |  |
| `context` | `context` | string |  |

### NovelCommentReply

NovelCommentReply 是一条小说评论回复：书评条目内嵌预览（detail_reply_list）、二级全量列表（NovelBookCommentReplies）与三级全量列表（NovelBookReplyReplies）共用同一形状，2026-12-25 匿名实测。CreateTimestamp 是 Unix 秒，UI 据此做相对时间分档。ReplyCount 是该条下挂的三级回复数（服务端字段 reply_cnt；三级条目恒 0——三级之间互回仍平铺在同一三级列表里，靠 ReplyToReplyID 指认被回的那条，服务端 level 恒为 2 不区分）。ReplyToCommentID 二级时是父书评 id、三级时是锚定的二级 id；ReplyToReplyID 为 "0"/空表示直接回锚点，非空是被回的具体回复 id（其作者名服务端不下发，调用方按 id 在同列表/锚点里查）。SubReplies 是服务端随二级条目下发的三级预览（sub_reply，实测至多 10 条，顺序原样保留上游），全量走 NovelBookReplyReplies。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `id` | `id` | string |  |
| `text` | `text` | string |  |
| `digg_count` | `diggCount` | int64 |  |
| `reply_count` | `replyCount` | int64 |  |
| `create_timestamp` | `createTimestamp` | int64 |  |
| `user_id` | `userId` | string |  |
| `user_name` | `userName` | string |  |
| `user_avatar` | `userAvatar` | string |  |
| `level` | `level` | int |  |
| `service_id` | `serviceId` | int |  |
| `reply_to_comment_id` | `replyToCommentId` | string |  |
| `reply_to_reply_id` | `replyToReplyId` | string |  |
| `sub_replies` | `subReplies` | [NovelCommentReply](#novelcommentreply) 列表 |  |
| `images` | `images` | [CommentImage](#commentimage) 列表 | Images 是附图/表情包贴纸（条目顶层 image_data/image_url），纯贴纸回复 Text 为空、只有这一项。 |

### NovelReplyPage

NovelReplyPage 是二级/三级回复全量列表的一页。翻页把 NextOffset 填回 NovelCommentReplyOptions.Offset；HasMore 为假即到底。Total 是该层总数（二级=data.reply_count，三级= data.count），与父条目 ReplyCount 同口径。Items 顺序原样保留上游（二级热度序分页、三级服务端时间正序分页），解析层不重排；跨页拼全量按返回先后拼接、只按 id 去重保留首次位置。注意逐页反转≠全局倒序：每页单独反转再拼接会在页边界形成分块倒挂；全局反转上游序也不等于时间正序（热度混排），两者都不做。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `items` | `items` | [NovelCommentReply](#novelcommentreply) 列表 |  |
| `total` | `total` | int64 |  |
| `has_more` | `hasMore` | bool |  |
| `next_offset` | `nextOffset` | int |  |

### NovelStatus

NovelStatus 是客户端的 NovelCreationStatus；未给出时为 -1。

取值是 int，已知的取值如下。服务端新增的取值也会原样保留。

| 常量 | 值 | 说明 |
|---|---|---|
| `NovelFinished` | `0` | 已完结 |
| `NovelOngoing` | `1` | 连载中 |
| `NovelUpdatedToday` | `3` | 今日更新 |

### PayType

PayType 是 pay_info.pay_type，取自 com.dragon.read.rpc.model.VideoPayType。

取值是 int，已知的取值如下。服务端新增的取值也会原样保留。

| 常量 | 值 | 说明 |
|---|---|---|
| `PayFree` | `0` | PayFree 表示无需账号即可观看。 |
| `PayVip` | `1` | PayVip 表示需要订阅。 |
| `PaySingle` | `2` | PaySingle 表示需要单次购买。 |

### Person

Person 是演员或角色的主页。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `user_id` | `userId` | string |  |
| `name` | `name` | string |  |
| `description` | `description` | string |  |
| `avatar_url` | `avatarUrl` | string |  |
| `tags` | `tags` | string 列表 | Tags 是主页上的头衔（"女演员"、"虚拟人物"）；Labels 是名字下方的小徽标（"水瓶座"）。 |
| `labels` | `labels` | string 列表 |  |
| `followers` | `followers` | int64 | Followers 是粉丝数；Likes 是获赞数。 |
| `likes` | `likes` | int64 |  |

### PlatformType

PlatformType 是 video_platform，取自 com.dragon.read.rpc.model.VideoPlatformType。

取值是 int，已知的取值如下。服务端新增的取值也会原样保留。

| 常量 | 值 | 说明 |
|---|---|---|
| `PlatformUnknown` | `0` | 未知；有声书带此值 |
| `PlatformDouyin` | `1` | 抖音 |
| `PlatformUGCVideo` | `2` | UGC 视频 |
| `PlatformOuter` | `3` | 站外与自制短剧 |
| `PlatformXigua` | `4` | 西瓜视频，电影来自这里 |
| `PlatformChameleon` | `5` | Chameleon |
| `PlatformMixed` | `1024` | 混合来源 |

### Playback

Playback 是一个已解析的匿名媒体模型。它描述服务端提供的内容，从不携带解密密钥或许可证材料。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `episode_id` | `episodeId` | string |  |
| `video_id` | `videoId` | string | VideoID 是分集背后的媒体 id。 |
| `media_type` | `mediaType` | string | MediaType 是服务端的媒体类型，例如 "video"。 |
| `duration_seconds` | `durationSeconds` | int |  |
| `expires_at` | `expiresAt` | int64 | ExpiresAt 是流 URL 失效的时间，单位是 unix 秒。 |
| `protected` | `protected` | bool | Protected 标记加密的分集；参见 Stream.Protected。 |
| `streams` | `streams` | [Stream](#stream) 列表 |  |
| `audio_url` | `audioUrl` | string | AudioURL 是分段（DASH）作品（如长片电影）的独立音轨。单文件的表示形式留空。 |

### RankBoard

RankBoard 是某个榜单内容下的一个榜（推荐榜、热播榜……）。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `id` | `id` | string |  |
| `name` | `name` | string |  |
| `selected` | `selected` | bool |  |

### RankChange

RankChange 是榜单行的变动（客户端中的 RankChangeType）。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `kind` | `kind` | [RankChangeKind](#rankchangekind) |  |
| `places` | `places` | int | Places 是该行变动的位数；新上榜或不变的行为 0。 |

### RankChangeKind

RankChangeKind 的取值即客户端的 RankChangeType。

取值是 int，已知的取值如下。服务端新增的取值也会原样保留。

| 常量 | 值 | 说明 |
|---|---|---|
| `RankNew` | `0` | 新上榜 |
| `RankUp` | `1` | 上升 RankChange.Places 位 |
| `RankDown` | `2` | 下降 RankChange.Places 位 |
| `RankUnchanged` | `3` | 名次不变 |

### RankContent

RankContent 是短剧榜单页的一个内容（全部、真人剧、漫剧、AI剧、系列剧、演员），带有自己的各个榜。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `id` | `id` | string |  |
| `name` | `name` | string |  |
| `selected` | `selected` | bool |  |
| `boards` | `boards` | [RankBoard](#rankboard) 列表 |  |

### RankItem

RankItem 是榜单的一行。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `rank` | `rank` | int | Rank 是服务端给该行的名次（参见 Position）。 |
| `votes` | `votes` | int64 | Votes 和 Kind 用于活动榜单行：分别是票数和服务端的条目类型，原样透传。 |
| `kind` | `kind` | int |  |
| `actor` | `actor` | string | Actor 在书籍榜单上是作者，在活动榜单或短剧演员榜上是演员名。 |
| `series_id` | `seriesId` | string |  |
| `title` | `title` | string |  |
| `cover_url` | `coverUrl` | string |  |
| `score` | `score` | string | Score 是显示的热度（"2550万热度"、"998万推荐"、"平台推荐"）。 |
| `episode_count` | `episodeCount` | int | EpisodeCount 由短剧榜单填充。 |
| `position` | `position` | int | Position 是该行在短剧榜单页上的名次，从 1 开始。Rank 是服务端自己的编号，在推广行前后会重复，在推荐榜上是个性化的。 |
| `promoted` | `promoted` | bool | Promoted 标记服务端插入短剧榜单的行：它显示 "平台推荐" 而非热度，名次照抄下一行（实测）。 |
| `actor_id` | `actorId` | string | ActorID、AvatarURL、Intro 和 Details 用于短剧榜单的演员行，该行的 Actor 是名字，Score 是人气。Intro 列出作品；Details 存放 "67部作品" 这样的行。 |
| `user_id` | `userId` | string | UserID 是演员的账号，即 ActorProfile 和 ActorWorks 接受的 id。 |
| `avatar_url` | `avatarUrl` | string |  |
| `intro` | `intro` | string |  |
| `details` | `details` | string 列表 |  |
| `change` | `change` | [RankChange](#rankchange) 或 null | Change 是该行相对上一期榜单的变动（如果有）。 |
| `description` | `description` | string | Description 是简介（video_desc），短剧榜单行可用时填充。 |
| `rating` | `rating` | string | Rating 是评分原文（如 "8.4"），来自 video_data.score。 |
| `heat_text` | `heatText` | string | HeatText 是热度文案（如 "4386万热度"），来自 secondary_info_list。 |
| `category` | `category` | string | Category 是主分类名（如 "剧情"），来自 sub_title_list 中 data_type=3 的项。 |
| `actors` | `actors` | string | Actors 是主演名（sub_title_list 中 data_type=23 的项，多个以 " / " 连接）。 |
| `tag_text` | `tagText` | string | TagText 是角标文案（如 "新剧"），来自 tag_info.text。 |

### RankList

RankList 是活动的一个榜单频道。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `id` | `id` | string |  |
| `name` | `name` | string |  |
| `type` | `type` | int | Type 和 Size 是服务端的榜单类型和长度，原样透传。 |
| `size` | `size` | int |  |

### Ranking

Ranking 是一个活动榜单页。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `list_name` | `listName` | string |  |
| `lists` | `lists` | [RankList](#ranklist) 列表 | Lists 是该活动的其他榜单频道。 |
| `items` | `items` | [RankItem](#rankitem) 列表 |  |
| `has_more` | `hasMore` | bool |  |
| `next_offset` | `nextOffset` | int | NextOffset 用于续取列表（RankRows 把它当作 offset）；SessionID 是服务端上报的分页会话。 |
| `activity_stage` | `activityStage` | int | ActivityStage 和 CanVote 是服务端上报的活动状态。 |
| `can_vote` | `canVote` | bool |  |
| `session_id` | `sessionId` | string |  |

### Recommend

Recommend 是一部短剧的相关视频单元：包含各行、单元标题，以及客户端为后续请求保留的分页会话。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `cell_title` | `cellTitle` | string |  |
| `session_id` | `sessionId` | string |  |
| `items` | `items` | [SeriesSummary](#seriessummary) 列表 |  |

### RelatedVideo

RelatedVideo 是小说关联的一部改编短剧（related_video 的 related_video_version_list 一条）：VideoVersionID 是短剧侧的 series_id，可直接进短剧详情；SubTitle 是副标题行（如集数/ 播放量文案），服务端给出时才有。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `video_version_id` | `videoVersionId` | string |  |
| `title` | `title` | string |  |
| `cover` | `cover` | string |  |
| `sub_title` | `subTitle` | string |  |

### RelatedWork

RelatedWork 是 plan 接口 show_type=547 格里的一部相关作品：SeriesID 可直接进短剧详情；TagText 是服务端原样下发的角标文案（tag_info.text：家族季为「第N季」，跨改编为「同IP」）；Upcoming 为真表示预约壳——集数为 0（episode_cnt=0，如废土第四季），此时副标题不写「共0集」，改写「即将上线」。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `series_id` | `seriesId` | string |  |
| `title` | `title` | string |  |
| `cover` | `cover` | string |  |
| `episode_count` | `episodeCount` | int |  |
| `score` | `score` | string |  |
| `season_index` | `seasonIndex` | int |  |
| `tag_text` | `tagText` | string |  |
| `vertical` | `vertical` | bool |  |
| `upcoming` | `upcoming` | bool |  |
| `season_count` | `seasonCount` | int | SeasonCount 是同 IP 该部剧相关行显示的季数：已上线季的行数，取系列剧行（Seasons，与详情页选季同一份数据）逐行判已上线后得出，待上线/预约季不计（用户 2026-12-08 定）；季表缺号也按实际行数算（如聚宝仙盆无 S7 行、已上线 15 行，显示 15）。不是本次 plan 返回里数出来的条数—— plan 每次只抽一部分季回来。全未上线时为 0，调用方据此不显示季数。 |

### ReviewAiItem

ReviewAiItem 是 AI 剧评总结的一个维度（extra.ai_summary.items）。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `dimension` | `dimension` | string |  |
| `text` | `text` | string |  |

### ReviewFilterTag

ReviewFilterTag 是剧评页顶部的筛选标签（extra.filter_tag）：点选后以 TagID 重新请求列表（business_param.tag_id）。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `id` | `id` | string |  |
| `name` | `name` | string |  |
| `count` | `count` | int64 |  |

### Season

Season 是合集（多季合集）中的一项。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `series_id` | `seriesId` | string |  |
| `title` | `title` | string |  |
| `index` | `index` | int | Index 是季序号，从 1 开始。 |
| `cover_url` | `coverUrl` | string |  |
| `episode_count` | `episodeCount` | int |  |
| `status` | `status` | [SeriesStatus](#seriesstatus) |  |
| `online_text` | `onlineText` | string | OnlineText 是平台给未上线季的上线文案（如 "预计12月19日上线"），来自系列行 sub_title_list；已上线季为空。 |
| `reserve_text` | `reserveText` | string | ReserveText 是未上线季的预约文案（如 "12.2万人预约"）。 |

### Series

Series 是一部短剧的详情视图。

包含 [SeriesSummary](#seriessummary) 的全部字段。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `status` | `status` | [SeriesStatus](#seriesstatus) | Status 是发布状态；PayType 是付费墙状态。 |
| `pay_type` | `payType` | [PayType](#paytype) |  |
| `content_type` | `contentType` | [ContentType](#contenttype) | ContentType 和 Platform 描述作品是什么、来自哪里（短剧、电影、漫剧……）。 |
| `platform` | `platform` | [PlatformType](#platformtype) |  |
| `heat` | `heat` | int64 | Heat 是原始热度分；App 将其显示为 "红果热度值N万"。 |
| `play_count` | `playCount` | int64 | PlayCount 是短剧的总播放量（series_play_cnt）。 |
| `follow_count` | `followCount` | int64 | FollowCount 和 DiggCount 是标题旁显示的计数。 |
| `digg_count` | `diggCount` | int64 |  |
| `created_at` | `createdAt` | 时间（RFC 3339 字符串） | CreatedAt 是发布时间（create_time，unix 秒）。 |
| `right_text` | `rightText` | string | RightText 是集数旁的角标（"更新至12集"）。 |
| `subtitles` | `subtitles` | string 列表 | Subtitles 是标题下方的简短状态行。 |
| `age_gate` | `ageGate` | int | AgeGate 对不受限的作品为 0。 |
| `is_multi_season` | `isMultiSeason` | bool | IsMultiSeason 标记属于多季合集的作品。 |
| `season_index` | `seasonIndex` | int | SeasonIndex 是该合集内的季序号，从 1 开始。 |
| `related_album_id` | `relatedAlbumId` | string | RelatedAlbumID 是各季共用的合集 id。 |
| `related_novel_book_id` | `relatedNovelBookId` | string | RelatedNovelBookID 是短剧改编的小说（如已公开）。 |
| `novel` | `novel` | [Novel](#novel) 或 null | Novel 是详情页链接的原著小说（video_relate_book），服务端给出时才有。 |
| `rows` | `rows` | [InfoRow](#inforow) 列表 | Rows 是详情页的次要信息行（季、分类、演员）。 |

### SeriesDetail

SeriesDetail 是一部短剧及其分集，由批量读取返回。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `series` | `series` | [Series](#series) 或 null |  |
| `episodes` | `episodes` | [Episode](#episode) 列表 |  |

### SeriesReviewItem

SeriesReviewItem 是一条剧评（整部剧维度的带分评论，与分集评论面板是两条流，见 Client.SeriesReviews）。在面板条目字段之外多带：评分（10 分制，服务端 expand.score）、评分后文案（expand.score_suffix_text，如「观看39分钟后点评」，服务端原文）、作者身份徽章（user_tag 的 user_title_info，如「出品方」，含官方给的文字/底色）与 VIP 图标。

包含 [CommentPanelItem](#commentpanelitem) 的全部字段。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `score` | `score` | float |  |
| `score_suffix` | `scoreSuffix` | string |  |
| `user_title` | `userTitle` | string |  |
| `user_title_color` | `userTitleColor` | string |  |
| `user_title_bg` | `userTitleBg` | string |  |
| `vip_icon` | `vipIcon` | string |  |

### SeriesReviewPage

SeriesReviewPage 是剧评流的一页。除评论条目与翻页游标外，首页还带 extra 区的整页数据：AI 总结（AiSummary 为总述，AiItems 为分维度）、筛选标签、可信分与打分人数、收藏数。翻页（带 cursor 的后续页）时这些字段服务端未必再给，调用方应保留首页的值。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `items` | `items` | [SeriesReviewItem](#seriesreviewitem) 列表 |  |
| `cursor` | `cursor` | string |  |
| `has_more` | `hasMore` | bool |  |
| `total` | `total` | int |  |
| `ai_summary` | `aiSummary` | string |  |
| `ai_items` | `aiItems` | [ReviewAiItem](#reviewaiitem) 列表 |  |
| `filter_tags` | `filterTags` | [ReviewFilterTag](#reviewfiltertag) 列表 |  |
| `credibility_score` | `credibilityScore` | float |  |
| `credibility_count` | `credibilityCount` | int64 |  |
| `collectors_count` | `collectorsCount` | int64 |  |

### SeriesReviewSummary

SeriesReviewSummary 是详情页剧评入口行要的摘要（旧版 book 剧评接口）：平台原文的人点评文案（如「114人点评」）、打分人数、评论数，以及首条剧评的评分与正文预览。整页数据走 SeriesReviews。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `context` | `context` | string |  |
| `score_count` | `scoreCount` | int64 |  |
| `comment_count` | `commentCount` | int64 |  |
| `first_score` | `firstScore` | float |  |
| `first_text` | `firstText` | string |  |
| `has_first` | `hasFirst` | bool |  |

### SeriesStatus

SeriesStatus 是短剧的发布状态，由 data.video_data.series_status 携带。

名称取自官方 App 的枚举 com.dragon.read.rpc.model.SeriesStatus（SeriesUpdating、SeriesEnd、SeriesUpdateTaday、SeriesUpdateStop）；值 0 和 1 也已在线上实测。

取值是 int，已知的取值如下。服务端新增的取值也会原样保留。

| 常量 | 值 | 说明 |
|---|---|---|
| `SeriesUpdating` | `0` | SeriesUpdating 是未完结的短剧（"更新至 N 集"）。 |
| `SeriesEnd` | `1` | SeriesEnd 是已完结的短剧（"全 N 集"）。 |
| `SeriesUpdatedToday` | `3` | SeriesUpdatedToday 是枚举中的“今日更新”状态（推断）。 |
| `SeriesUpdateStopped` | `4` | SeriesUpdateStopped 是枚举中的“停止更新”状态（推断）。 |

### SeriesSummary

SeriesSummary 是公开目录中的一行。ID 和标题是稳定字段。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `id` | `id` | string |  |
| `title` | `title` | string |  |
| `description` | `description` | string |  |
| `cover_url` | `coverUrl` | string |  |
| `cover_expires_at` | `coverExpiresAt` | 时间（RFC 3339 字符串） | CoverExpiresAt 是 CoverURL 的签名过期时间（x-expires）；过期后要从 API 重新获取封面。 |
| `episode_count` | `episodeCount` | int |  |
| `author` | `author` | string | Author、Category 和 Words 由分类页的行填充。 |
| `category` | `category` | string |  |
| `words` | `words` | int64 |  |
| `heat_text` | `heatText` | string | HeatText 是服务端给的热度文案（如 "5418万热度"），来自推荐理由/次要信息行。 |
| `rating` | `rating` | string | Rating 是评分原文（如 "8.4"），只有部分列表面（搜索/榜单）提供。 |
| `tags` | `tags` | string | Tags 是分类名以 "·" 连接的标签串（如 "剧情·重生·逆袭"）。 |
| `list_play_count` | `listPlayCount` | int64 | PlayCount 是播放量（series_play_cnt / play_cnt），可用时填充。JSON 名用 list_play_count，避免与 Series.PlayCount（play_count）冲突。 |
| `platform_code` | `platformCode` | int | PlatformCode 是 video_platform（0=书籍/有声书，其余为视频平台），列表面可用时填充。JSON 名用 platform_code，避免与 Series.Platform（同名 platform）冲突。 |
| `total_price` | `totalPrice` | int64 | TotalPrice 是书籍的整本币价（total_price），>0 表示该书参与金币付费；0 表示免费。只在书籍列表面（分类落地页）填充。 |
| `audio_book_ids` | `audioBookIds` | string 列表 | AudioBookIDs 是该小说关联的真人有声书 book_id 列表（related_audio_bookids），只在书籍列表面填充。 |

### ShareInfo

ShareInfo 是官方分享面板点开时服务端现生成的分享载荷（GET /reading/user/share/info/v1/，见 sdk.ShareInfo）。字段原样透传上游 ShareInfo/ShareBookInfo，调用方按官方组装口径拼 title/desc/link/image，不要自己造短链：- 小说 title = Text 非空取 Text，否则「推荐一本好书《BookName》」；desc = SubText 非空取 SubText，否则 BookAbstract；image = ThumbURL；link = ShareURL（ShortURL 为短链形态）。- 短剧 title = BookTitleFmt 以剧名格式化（如「跟我一起免费看《%s》」），缺失时同式兜底；desc = SubText 或 BookAbstract；image = ThumbURL；link = ShareURL。

ClipboardText 是官方「复制链接」整段文案（含口令/短链），CopyLinkText 是复制链接标题文案。Schema 是唤起官方 App 的 dragon8662:// 深链，第三方分享不要用它当 link（微信打不开）。DetailOptShareURL、PosterWithQRCodeText、PosterNoQRCodeText、WeiboShareText、ScreenshotURL 是官方详情/海报/微博/截图分享字段，原样透传，上游未下发时为空。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `text` | `text` | string |  |
| `sub_text` | `subText` | string |  |
| `share_url` | `shareUrl` | string |  |
| `short_url` | `shortUrl` | string |  |
| `detail_opt_share_url` | `detailOptShareUrl` | string |  |
| `schema` | `schema` | string |  |
| `clipboard_text` | `clipboardText` | string |  |
| `copy_link_text` | `copyLinkText` | string |  |
| `cover_url` | `coverUrl` | string |  |
| `poster_cover_url` | `posterCoverUrl` | string |  |
| `video_cover_url` | `videoCoverUrl` | string |  |
| `screenshot_url` | `screenshotUrl` | string |  |
| `poster_with_qrcode_text` | `posterWithQrcodeText` | string |  |
| `poster_no_qrcode_text` | `posterNoQrcodeText` | string |  |
| `weibo_share_text` | `weiboShareText` | string |  |
| `unique_share_id` | `uniqueShareId` | string |  |
| `has_landing_page` | `hasLandingPage` | bool |  |
| `status` | `status` | int |  |
| `book_id` | `bookId` | string |  |
| `book_name` | `bookName` | string |  |
| `book_title_fmt` | `bookTitleFmt` | string |  |
| `book_abstract` | `bookAbstract` | string |  |
| `thumb_url` | `thumbUrl` | string |  |
| `author` | `author` | string |  |
| `category` | `category` | string |  |
| `tags` | `tags` | string |  |
| `serial_count` | `serialCount` | int |  |

### ShortFilterPage

ShortFilterPage 是符合筛选条件的短剧的一页。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `items` | `items` | [SeriesSummary](#seriessummary) 列表 |  |
| `has_more` | `hasMore` | bool |  |
| `cursor` | `cursor` | string | Cursor 用于续取列表；它携带已展示的短剧，服务端会跳过它们。 |

### ShortRanking

ShortRanking 是短剧榜单的一页。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `contents` | `contents` | [RankContent](#rankcontent) 列表 | Contents 是该页的目录：每个内容及其各个榜。 |
| `content` | `content` | string | Content 和 Board 是本页对应的 ID。 |
| `board` | `board` | string |  |
| `version` | `version` | string | Version 是服务端上报的榜单版本。 |
| `items` | `items` | [RankItem](#rankitem) 列表 |  |
| `has_more` | `hasMore` | bool |  |
| `cursor` | `cursor` | string |  |

### Stream

Stream 是媒体模型中的一个表示形式。Protected 标记官方客户端在内部解密的表示形式；sdk.ContentKey 从模型的 KeyMaterial 还原它的密钥。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `definition` | `definition` | string | Definition 是分辨率标签（"720p"）；Quality 是服务端的画质标签（"normal"）。 |
| `quality` | `quality` | string |  |
| `codec` | `codec` | string |  |
| `width` | `width` | int |  |
| `height` | `height` | int |  |
| `bitrate` | `bitrate` | int64 | Bitrate 的单位是 bit/s；Size 是文件大小，单位是字节。 |
| `size` | `size` | int64 |  |
| `url` | `url` | string | BackupURL 是同一文件的第二个 CDN 地址（BackupURLs 的首个，为旧调用方保留）；BackupURLs 是全部备用 CDN 地址（不含 URL 本身、已去重），下载传输在主地址限速/失败时逐个轮换。 |
| `backup_url` | `backupUrl` | string |  |
| `backup_urls` | `backupUrls` | string 列表 |  |
| `hls` | `hls` | bool | HLS 标记 m3u8 播放列表；Dash 标记分段（DASH）的表示形式。 |
| `dash` | `dash` | bool |  |
| `protected` | `protected` | bool |  |
| `encryption` | `encryption` | string | Encryption 是受保护流的加密方案，例如 "cenc-aes-ctr"。 |

### Suggestion

Suggestion 是一条搜索建议。Text 是搜索框显示的文本；Keyword 是它提交的内容（直达行为内容 ID）。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `text` | `text` | string |  |
| `keyword` | `keyword` | string |  |
| `kind` | `kind` | int | Kind 是服务端的行类型，原样透传。 |

### ToneEntry

ToneEntry 是音色表里的一条可选音色。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `id` | `id` | int | ID 是 TTS 音色 id（>0）；真人主播条目为 0。 |
| `title` | `title` | string | Title 是展示名：TTS 如「成熟大叔音升级版」，真人如「主播：海风飨风林」。 |
| `description` | `description` | string | Description 是 TTS 音色的风格短描述（如「超自然」），真人条目为空。 |
| `badge` | `badge` | string | Badge 是 TTS 音色的角标（如「多角色」），无角标时为空。 |
| `human` | `human` | bool | Human 表示真人主播条目：收听它要切到 ABookID 那本有声书以 tone_id=0 播放（章节按序号与小说对齐）。TTS 条目为 false，直接在小说 id 上以 tone_id=ID 播放。 |
| `abook_id` | `abookId` | string | ABookID 是真人主播的有声书 id；TTS 条目为空。 |

### ToneInfo

ToneInfo 是有声书的音色信息：这本书是否有可播的音色，以及（当本书本身是有声书时）它对应的小说 book_id。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `relate_novel_id` | `relateNovelId` | string |  |
| `has_tones` | `hasTones` | bool |  |
| `has_audio_tones` | `hasAudioTones` | bool | HasAudioTones 表示本书有真人主播录制音色（audio_tones 非空）：这类书 playinfo 用 tone_id=0 即主播原声。 |
| `recommend_tone` | `recommendTone` | int | RecommendTone 是服务端推荐的 TTS 音色 id（recommend_tone）；纯 TTS 书没有 0 号音色，playinfo 必须传真实音色 id。 |
| `tts_tone_ids` | `ttsToneIds` | int 列表 | TTSToneIDs 是本书可用的 TTS 音色 id 列表（tts_tones）。 |
| `tones` | `tones` | [ToneEntry](#toneentry) 列表 | Tones 是完整的音色表（真人主播在前、TTS 在后），带名称，供调用方做音色选择。注意音色表要查「小说 id」的那份：小说的真人主播是独立的有声书（ABookID），TTS 音色挂在小说 id 下；有声书自身的音色表里 audio_tones 只含它自己。 |

### Work

Work 是某人出演的一部短剧。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `series_id` | `seriesId` | string |  |
| `title` | `title` | string |  |
| `description` | `description` | string |  |
| `cover_url` | `coverUrl` | string |  |
| `cover_expires_at` | `coverExpiresAt` | 时间（RFC 3339 字符串） |  |
| `episode_count` | `episodeCount` | int |  |
| `tags` | `tags` | string 列表 | Tags 是卡片上的各行，例如 "爱情" 和 "70集"。 |
| `heat` | `heat` | int64 | Heat 是短剧的原始热度分；Plays 是其播放量。 |
| `plays` | `plays` | int64 |  |

### WorkPage

WorkPage 是某人作品的一页（主页上的剧作）。

| 字段 | 驼峰 | 类型 | 说明 |
|---|---|---|---|
| `items` | `items` | [Work](#work) 列表 |  |
| `has_more` | `hasMore` | bool |  |
| `cursor` | `cursor` | string |  |

## 查询参数

查询参数的字段全部可选，不填表示不传。字段名在各语言里都是驼峰。

### DiscoverOptions

DiscoverOptions 选择一个发现页。Channel 是书城频道名，空频道即推荐。Cursor 是上一页给出的令牌。

| 字段 | 类型 | 说明 |
|---|---|---|
| `cursor` | string |  |
| `channel` | string |  |

### SearchOptions

SearchOptions 选择一个搜索页。Tab 取值为综合、剧集、视频、讨论、小说、用户或听书，空 tab 即综合。Cursor 是下一个偏移量。

| 字段 | 类型 | 说明 |
|---|---|---|
| `cursor` | string |  |
| `pageSize` | int |  |
| `tab` | string |  |
| `filters` | string 列表 | Filters 把综合 tab 收窄到 SearchFilter* 值；选多个时互相放宽。游标不携带这些筛选，所以要连同游标传入相同的筛选。 |

### EpisodeOptions

EpisodeOptions 选择一个分集页。游标不在第 1 阶段的范围内。

| 字段 | 类型 | 说明 |
|---|---|---|
| `cursor` | string |  |
| `pageSize` | int |  |

### DanmakuOptions

DanmakuOptions 选择一页弹幕。

Cursor 是上一页给出的令牌。Cursor 为空时，从 StartMs（这一集的播放位置，单位毫秒）读起，0 即开头；播放器拖动进度条后，用新的位置重新读。服务端从包含这个位置的那一段开始返回，所以第一页可能带着这个位置之前一点的弹幕。Cursor 和 StartMs 只能给一个。

PageSize 是一页最多几条，0 取官方播放器的 90；服务端每页给出的条数有上限，再大也不会更多。

| 字段 | 类型 | 说明 |
|---|---|---|
| `cursor` | string |  |
| `startMs` | int64 |  |
| `pageSize` | int |  |

### LandingOptions

LandingOptions 选择一个分类落地页。

Tab 是 Categories 给出的 tab 值：8（全部，默认）、1（男生）或 0（女生）。Filters 把 CategoryPage.Filters 中的筛选组键（book_status、sort_by、sub_category、word_type）映射到该组的某个选项值。Cursor 是上一页的 NextOffset。

| 字段 | 类型 | 说明 |
|---|---|---|
| `tab` | string |  |
| `filters` | string 到 string 的映射 |  |
| `cursor` | string |  |

### NewReleaseQuery

NewReleaseQuery 选择上新日历中的一天：Date 格式为 YYYYMMDD（空即今天），Cursor 是上一页的 Cursor，它带有所在的日期。

| 字段 | 类型 | 说明 |
|---|---|---|
| `date` | string |  |
| `cursor` | string |  |

### ShortFilterQuery

ShortFilterQuery 在筛选页（筛选）上挑选短剧。

Selections 把 FilterRow.Key 映射到选中的选项 Values；缺省的行即全部。Cursor 是上一页的 Cursor。

| 字段 | 类型 | 说明 |
|---|---|---|
| `selections` | string 到 string 列表 的映射 |  |
| `cursor` | string |  |

### ShortRankQuery

ShortRankQuery 选择一个短剧榜单。Content 是 RankContent ID（all、human、comic_series_rank、ai_playlet、series_album；空即 all），Board 是它的某个 RankBoard ID（空即服务端对该 content 的默认值）。Cursor 是上一页的 Cursor。

| 字段 | 类型 | 说明 |
|---|---|---|
| `content` | string |  |
| `board` | string |  |
| `cursor` | string |  |

### CommentOptions

CommentOptions 选择 comment/list 的一个时间窗口。StartOffsetMs 是窗口在分集时间轴上的起始毫秒（首窗为 0，之后用上一窗的 NextStartMs）；Cursor 是上一窗给出的游标（首窗为空）；DurationMs 是分集总时长毫秒。

| 字段 | 类型 | 说明 |
|---|---|---|
| `startOffsetMs` | int64 |  |
| `cursor` | string |  |
| `durationMs` | int64 |  |

### PanelCommentOptions

PanelCommentOptions 是评论面板流的一页请求。Cursor 是上一页给出的游标（首页为空）；Count 是每页条数（<=0 时用官方默认 10）。

| 字段 | 类型 | 说明 |
|---|---|---|
| `cursor` | string |  |
| `count` | int |  |

### ReplyCommentOptions

ReplyCommentOptions 是二级回复流的一页请求。Cursor 是上一页给出的游标（首页为空）；Count 是每页条数（<=0 时用官方默认 10）。

| 字段 | 类型 | 说明 |
|---|---|---|
| `cursor` | string |  |
| `count` | int |  |

### SeriesReviewOptions

SeriesReviewOptions 是剧评流的一页请求。Cursor 是上一页给出的游标（首页为空，服务端原样回传）；Count 是每页条数（<=0 时用 10）；TagID 非空时按该筛选标签过滤（extra.filter_tag 里的 tag_id）。

| 字段 | 类型 | 说明 |
|---|---|---|
| `cursor` | string |  |
| `count` | int |  |
| `tag_id` | string |  |

### SeriesReviewReplyOptions

SeriesReviewReplyOptions 是剧评二级回复流的一页请求。

| 字段 | 类型 | 说明 |
|---|---|---|
| `cursor` | string |  |
| `count` | int |  |

### BookDirectoryOptions

BookDirectoryOptions 是目录增量校验参数：填上次落盘的三个 md5（BookDirectory 的 BookInfoMD5/CatalogMD5/ItemListMD5），命中的段服务端不再下发（见 model.BookDirectory）。全空 = 全量拉取。

| 字段 | 类型 | 说明 |
|---|---|---|
| `book_info_md5` | string |  |
| `catalog_md5` | string |  |
| `item_list_md5` | string |  |

### NovelCommentOptions

NovelCommentOptions 是书评/章评一页请求。Offset 是上一页给出的 NextOffset（首页 0）；Count <=0 时用 10。

| 字段 | 类型 | 说明 |
|---|---|---|
| `offset` | int |  |
| `count` | int |  |

### NovelCommentReplyOptions

NovelCommentReplyOptions 是二级/三级回复全量列表的一页请求。Offset 是上一页给出的 NextOffset（首页 0）；Count <=0 时用 20（服务端 50/页实测可取，热帖建议 50 减少往返）。ServiceID 取父条目的 ServiceID（书评实测 2、章评 4），服务端必传、缺失回 101003；<=0 时按书评的 2 发送。

| 字段 | 类型 | 说明 |
|---|---|---|
| `offset` | int |  |
| `count` | int |  |
| `service_id` | int |  |

### ShareInfoOptions

ShareInfoOptions 是 ShareInfo 的请求参数，口径对齐官方 Java 层构造（参考实现，未复制代码）：- 小说/有声：ShareType + GroupID=book_id 即可，官方不带 entrance；有声另可带 ToneID。- 短剧：ShareTypeVideo + GroupID=series_id，另带 AlbumID、CurrentChapterID=当前集 episode_id、FirstChapterID=首集 episode_id、Entrance（如 video_detail_share_button / video_player_share_button）、ShareTimestamp。

| 字段 | 类型 | 说明 |
|---|---|---|
| `share_type` | int |  |
| `group_id` | string |  |
| `album_id` | string |  |
| `current_chapter_id` | string |  |
| `first_chapter_id` | string |  |
| `entrance` | string |  |
| `tone_id` | int64 |  |
| `share_timestamp` | int64 |  |
| `share_channel` | string |  |
| `only_share_status` | bool 或 null |  |
| `item_id` | string |  |
| `video_type` | int 或 null | VideoType 对齐官方 VideoDetailVideoType：0 Default、1 PUGC。官方短剧分享恒带（非 PUGC 为 0），故用指针区分未传与 0。 |
