# Novel 目录探针证据（2026-12-26）

性质：目录抽屉（连载行/精简·详细/字数日期/卷名/摘要/封面页）改代码前的
live anonymous 探针 + 官方 Java 层反编译对照。临时匿名身份
（AutoRotateIdentity 关），串行间隔 ≥900ms，只记 code/字段名/计数/长度。
锚点书：《序列：吃神者》`7346057588347259929`（连载）、
《风月不相关》`6497813467410467854`（完结）、
《山野珠子，竟是上古仙源》`6918665604895345677`（连载）、
《不负朝阳，不负期许！》`6946908492816976927`（完结）。

## 连载至N章 · 连续更新N天

官方 `TabCatalogFragment.wh()` 传
`isSerial()/lastPublishTime/keepPublishDays/serialCount`，
文案逻辑在 `BookUtils.getDetailCatalogDescrpition`：

- 非连载：`共N章 · 已完结`
- 连载且 `keep_publish_days >= 3`：`连载至N章 · 连续更新N天`
- 连载且天数 < 3：`连载至N章 · {最近更新描述}`（1分钟前/分钟/小时/天前/
  MM-dd更新/yyyy-MM-dd更新，超过一年为空；入参是 last_publish_time 秒）
- `creation_status`：0=已完结、1=连载中、4=停更、-1=错误
  （BookCreationStatus 枚举）；isSerial 含连载/停更/未知值。
- N 是 `serial_count`（=目录条目数），不是末章章号：吃神者
  serial_count=2137、末章标题「第2136章」；风月 209 /「第208章」。

实测：吃神者 creation_status="1"、keep_publish_days="1018"
（keep_update_days 同值，官方用前者）、last_publish_time 有值；
风月 creation_status="0"、keep_publish_days="0"、无 keep_update_days 字段。
SDK 已映射 `BookDetail.KeepPublishDays/LastPublishTime`（CreationStatus 原有）。

## 精简（标题字数）/ 详细（显示摘要）

官方 `op5.d` 两档：0=`精简(标题字数)`、1=`详细(显示摘要)`，选择持久化；
详细摘要来自 AIGC 接口（CatalogAigcHelper，100 章/批、本地缓存、
is_review 的摘要不展示、未加载完时临时切回精简并 toast
「详细目录加载中，优先为您展示精简目录」）：

- `GET /reading/reader/item_summary/mget/v1/?book_id=&item_ids=逗号拼接`
- 匿名实测 code=0，`data.summary_item_data[]={item_id,summary,is_review}`，
  每章摘要约 300–395 字，返回顺序与请求无关、按 item_id 对齐。
- SDK 已接 `ChapterSummaries`（内部分批 100、去重、任一批失败整体报错）。

## 章字数 / 日期 / 卷名

目录 `item_data_list[]` 每章带 `chapter_word_number`（数字）、
`first_pass_time`（Unix 秒）、`volume_name`，四本锚点书全章有值。
卷名实测：吃神者/山野珠子/不负朝阳全书 `第一卷：默认`；
风月 `分卷`×201 + `曾记否`×7 + 空×1（真分卷）。
注意 `catalog_data` 不是分卷：吃神者回 2137 条逐章条目
（catalog_id==item_id、catalog_title=章名），其余三本为 null；
SDK 解析已丢弃逐章条目，只保留多章聚合的真分卷条目。
App 现有目录走 listEpisodes（Episode 无字数/日期/卷名），
但 episode id 与目录 item_id 完全一致（风月 209/209 对齐），
按 id 合并 bookDirectory 元数据即可，不换目录主链。

## 摘要 / 简介 / 封面页

- 书简介：detail `abstract`（+`sub_abstract`）四本皆有（99–164 字），
  SDK `BookDetail.Abstract/SubAbstract` 原有；详情页此前只用
  Series.description，现优先 abstract。
- 封面：detail `thumb_url/detail_page_thumb_url` 有值（SDK Cover/DetailCover）。
- 封面页条目：四本目录均无「封面」条目（chapter_type 全 0、标题全为章名），
  `title_page_tags` 四本皆 null，detail `content` 是首章 HTML 预览而非扉页。
  结论：匿名面无独立封面页数据，不造假条目；抽屉头部用封面图+简介呈现。
- 另观察到目录 `update_notice_list`（吃神者 1 条：第2137章 +
  scheduled_update_time 毫秒），本次未接 UI。

## 精简/详细行渲染（2026-12-26 补反编译）

官方 `qp5.e.q3`（目录 adapter）：模式 `g!=0`（详细）且非卷头行时
摘要卡（MoreActionTextView，12sp、浅底圆角、蓝链色）恒显示，
状态文案：未拉到且加载中「加载中...」；未拉到且未加载
「加载失败，请稍后重试」（点卡触发重拉）；`is_review`
「该章节暂不支持展示，点击到原文查看」；否则摘要正文两行省略 +
右下蓝「前往正文」。精简（g=0）卡片 GONE，只剩标题+字数/日期。
切换到详细（`caloglayout.a.q(1)`）立即切模式并触发加载，行先出
「加载中...」卡；但带详细偏好打开目录且摘要未加载时
（`TabCatalogFragment.vh`）临时切精简 + toast
「详细目录加载中，优先为您展示精简目录」。
加载（CatalogAigcHelper）：100 章/批 `Single.merge` 并行、单批
失败 onErrorReturn 空表不拖垮全书、结果落盘缓存
（`prefix_catalog_aigc_cache_<bookId>`）且全部完成后才发布内存表。
我方旧实现全书串行拉齐才发布、任一批失败整份丢弃，拉取期间与
失败后详细行与精简行一模一样——已改当前章批优先逐批渐进发布 +
官方状态卡（不落盘缓存，进程内缓存）。

## 目录行尺寸（官方 layout 反编译，2026-12-26）
官方目录行 layout（qp5.e inflate 0x7f05081a）：左右 padding 16dp、
上下 11dp；章标题 15sp 单行省略；字数/日期 12sp、上边距 4dp；
摘要卡 12sp、padding 8dp、上边距 8dp、固定 2 行、
lineSpacingExtra 4dp、includeFontPadding=false。
即精简行约 66dp、详细行约 122dp。我方标题 13.5sp/字数日期 11sp/
摘要 12sp 行高 16sp、行上下 11dp，比官方更密；两处目录
（详情抽屉+阅读器抽屉）整体 fontScale 钉死 1，不随手机系统
字体放大。
