// 由 go run ./bindings/mobile/gen 生成，请勿手工修改。

package dev.openhongguo

import org.json.JSONArray
import org.json.JSONObject

/** Album 是多季的合集，来自 /novel/player/album_detail/v1/。 */
data class Album(
    val id: String = "",
    val title: String = "",
    val description: String = "",
    val coverUrl: String = "",
    val coverExpiresAt: String = "",
    val seasonCount: Int = 0,
    val seasons: List<Season> = emptyList(),
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("id", id)
        put("title", title)
        put("description", description)
        put("cover_url", coverUrl)
        put("cover_expires_at", coverExpiresAt)
        put("season_count", seasonCount)
        put("seasons", JSONArray(seasons.map { it.toJson() }))
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): Album = Album(
            id = o.opt("id").asString(),
            title = o.opt("title").asString(),
            description = o.opt("description").asString(),
            coverUrl = o.opt("cover_url").asString(),
            coverExpiresAt = o.opt("cover_expires_at").asString(),
            seasonCount = o.opt("season_count").asInt(),
            seasons = o.opt("seasons").asList { Season.fromJson(it.asObject()) },
        )
    }
}

/**
 * BookAdaptation 是一本小说的一部改编作品（阅读器「更多改编」
 * recommend_data_plan source=5 的 show_type=376「关联作品」格
 * video_data 一条）：SeriesID 可直接进短剧详情；ContentType 是
 * 上游 content_type（1004=漫剧、1/7=短剧，见 ContentType 枚举）；
 * Score 是服务端评分原文（如 "8.3"，官方面板作推荐值展示）；
 * PlayCount 是 play_cnt；EpisodeCount 为 0 表示预约/未上线壳。
 */
data class BookAdaptation(
    val seriesId: String = "",
    val title: String = "",
    val cover: String = "",
    val contentType: Int = 0,
    val episodeCount: Int = 0,
    val score: String = "",
    val playCount: Long = 0L,
    val vertical: Boolean = false,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("series_id", seriesId)
        put("title", title)
        put("cover", cover)
        put("content_type", contentType)
        put("episode_count", episodeCount)
        put("score", score)
        put("play_count", playCount)
        put("vertical", vertical)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): BookAdaptation = BookAdaptation(
            seriesId = o.opt("series_id").asString(),
            title = o.opt("title").asString(),
            cover = o.opt("cover").asString(),
            contentType = o.opt("content_type").asInt(),
            episodeCount = o.opt("episode_count").asInt(),
            score = o.opt("score").asString(),
            playCount = o.opt("play_count").asLong(),
            vertical = o.opt("vertical").asBoolean(),
        )
    }
}

/**
 * BookDetail 是一本小说的详情本体（bookapi/detail/v1/，2026-12-23
 * 匿名实测 code=0；目录 all_items 的 book_info 同形）。
 * TotalPrice / IsPubPay 只是展示元数据：匿名正文全通实测已证它们
 * 不拦截阅读，不得用作门控或付费墙文案依据。
 */
data class BookDetail(
    val id: String = "",
    val title: String = "",
    val author: String = "",
    val authorId: String = "",
    val authorAvatar: String = "",
    val abstract: String = "",
    val subAbstract: String = "",
    val cover: String = "",
    val detailCover: String = "",
    val category: String = "",
    val completeCategory: String = "",
    val tags: List<String> = emptyList(),
    val genre: Int = 0,
    val genreType: Int = 0,
    val gender: Int = 0,
    /**
     * CreationStatus / UpdateStatus / Status 原样透传上游状态码
     * （creation_status / update_status / status），语义随书型而变，
     * 调用方不要写死枚举文案之外的逻辑。
     */
    val creationStatus: Int = 0,
    val updateStatus: Int = 0,
    val status: Int = 0,
    val serialCount: Int = 0,
    val chapterNumber: Int = 0,
    val wordNumber: Long = 0L,
    val readCount: Long = 0L,
    val readCountAll: Long = 0L,
    /** ReadCountText / SubInfo 是上游原文案（如「1680人在读」）。 */
    val readCountText: String = "",
    val subInfo: String = "",
    val score: Double = 0.0,
    val scoreText: String = "",
    /**
     * FirstChapterItemID / LastChapterItemID 是首末章 item_id，
     * 标题原样（禁止用序号合成「第N章」）。
     */
    val firstChapterItemId: String = "",
    val firstChapterTitle: String = "",
    val lastChapterItemId: String = "",
    val lastChapterTitle: String = "",
    /** LastChapterUpdateTime 是 last_chapter_update_time（Unix 秒）。 */
    val lastChapterUpdateTime: Long = 0L,
    /**
     * KeepPublishDays / LastPublishTime 是 keep_publish_days /
     * last_publish_time：官方目录头行「连载至N章 · 连续更新N天」
     * 的入参（TabCatalogFragment 传 isSerial/lastPublishTime/
     * keepPublishDays/serialCount，2026-12-26 匿名实测连载书
     * keep_publish_days=1018、完结书为 0 且无 keep_update_days）。
     * CreationStatus 语义：0=已完结、1=连载中、4=停更
     * （BookCreationStatus 枚举），isSerial 含停更与未知值。
     */
    val keepPublishDays: Int = 0,
    val lastPublishTime: Long = 0L,
    /**
     * RelatedAudioBookID 是 related_audio_book_id（"0"/空 = 无独立
     * 有声书；真人主播挂在该 id 下，见 ToneInfo）。
     */
    val relatedAudioBookId: String = "",
    val ttsStatus: Int = 0,
    /**
     * Tones 是 tones 字段拆出的 TTS 音色 id（详情面口径，
     * 完整音色表走 ToneInfo）。
     */
    val tones: List<Int> = emptyList(),
    val totalPrice: Long = 0L,
    val isPubPay: Boolean = false,
    val publisher: String = "",
    val isbn: String = "",
    val roles: List<String> = emptyList(),
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("id", id)
        put("title", title)
        put("author", author)
        put("author_id", authorId)
        put("author_avatar", authorAvatar)
        put("abstract", abstract)
        put("sub_abstract", subAbstract)
        put("cover", cover)
        put("detail_cover", detailCover)
        put("category", category)
        put("complete_category", completeCategory)
        put("tags", JSONArray(tags))
        put("genre", genre)
        put("genre_type", genreType)
        put("gender", gender)
        put("creation_status", creationStatus)
        put("update_status", updateStatus)
        put("status", status)
        put("serial_count", serialCount)
        put("chapter_number", chapterNumber)
        put("word_number", wordNumber)
        put("read_count", readCount)
        put("read_count_all", readCountAll)
        put("read_count_text", readCountText)
        put("sub_info", subInfo)
        put("score", score)
        put("score_text", scoreText)
        put("first_chapter_item_id", firstChapterItemId)
        put("first_chapter_title", firstChapterTitle)
        put("last_chapter_item_id", lastChapterItemId)
        put("last_chapter_title", lastChapterTitle)
        put("last_chapter_update_time", lastChapterUpdateTime)
        put("keep_publish_days", keepPublishDays)
        put("last_publish_time", lastPublishTime)
        put("related_audio_book_id", relatedAudioBookId)
        put("tts_status", ttsStatus)
        put("tones", JSONArray(tones))
        put("total_price", totalPrice)
        put("is_pub_pay", isPubPay)
        put("publisher", publisher)
        put("isbn", isbn)
        put("roles", JSONArray(roles))
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): BookDetail = BookDetail(
            id = o.opt("id").asString(),
            title = o.opt("title").asString(),
            author = o.opt("author").asString(),
            authorId = o.opt("author_id").asString(),
            authorAvatar = o.opt("author_avatar").asString(),
            abstract = o.opt("abstract").asString(),
            subAbstract = o.opt("sub_abstract").asString(),
            cover = o.opt("cover").asString(),
            detailCover = o.opt("detail_cover").asString(),
            category = o.opt("category").asString(),
            completeCategory = o.opt("complete_category").asString(),
            tags = o.opt("tags").asList { it.asString() },
            genre = o.opt("genre").asInt(),
            genreType = o.opt("genre_type").asInt(),
            gender = o.opt("gender").asInt(),
            creationStatus = o.opt("creation_status").asInt(),
            updateStatus = o.opt("update_status").asInt(),
            status = o.opt("status").asInt(),
            serialCount = o.opt("serial_count").asInt(),
            chapterNumber = o.opt("chapter_number").asInt(),
            wordNumber = o.opt("word_number").asLong(),
            readCount = o.opt("read_count").asLong(),
            readCountAll = o.opt("read_count_all").asLong(),
            readCountText = o.opt("read_count_text").asString(),
            subInfo = o.opt("sub_info").asString(),
            score = o.opt("score").asDouble(),
            scoreText = o.opt("score_text").asString(),
            firstChapterItemId = o.opt("first_chapter_item_id").asString(),
            firstChapterTitle = o.opt("first_chapter_title").asString(),
            lastChapterItemId = o.opt("last_chapter_item_id").asString(),
            lastChapterTitle = o.opt("last_chapter_title").asString(),
            lastChapterUpdateTime = o.opt("last_chapter_update_time").asLong(),
            keepPublishDays = o.opt("keep_publish_days").asInt(),
            lastPublishTime = o.opt("last_publish_time").asLong(),
            relatedAudioBookId = o.opt("related_audio_book_id").asString(),
            ttsStatus = o.opt("tts_status").asInt(),
            tones = o.opt("tones").asList { it.asInt() },
            totalPrice = o.opt("total_price").asLong(),
            isPubPay = o.opt("is_pub_pay").asBoolean(),
            publisher = o.opt("publisher").asString(),
            isbn = o.opt("isbn").asString(),
            roles = o.opt("roles").asList { it.asString() },
        )
    }
}

/**
 * BookDirectory 是 directory/all_items/v1/ 的结果：整本目录一次下发。
 * 带 md5 回传（BookDirectoryOptions）时，命中的段服务端不再下发：
 * ItemListHit 为真时 Chapters 为空、CatalogHit 为真时 Volumes 为空，
 * 调用方应保留本地快照；BookInfo 段实测不命中（计数易变），
 * Book 恒有值。三个 MD5 是本次 field_cache_status 给出的新值，
 * 落盘后下次回传；注意命中段不回 md5（为空），此时保留旧值，
 * 且 item 段 md5 实测在两个值间交替，偶发不命中属正常、
 * 以返回的章节为准刷新快照即可（2026-12-23 实测）。
 */
data class BookDirectory(
    val book: BookDetail? = null,
    val chapters: List<Chapter> = emptyList(),
    val volumes: List<BookVolume> = emptyList(),
    val bookInfoMd5: String = "",
    val catalogMd5: String = "",
    val itemListMd5: String = "",
    val bookInfoHit: Boolean = false,
    val catalogHit: Boolean = false,
    val itemListHit: Boolean = false,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("book", book?.toJson())
        put("chapters", JSONArray(chapters.map { it.toJson() }))
        put("volumes", JSONArray(volumes.map { it.toJson() }))
        put("book_info_md5", bookInfoMd5)
        put("catalog_md5", catalogMd5)
        put("item_list_md5", itemListMd5)
        put("book_info_hit", bookInfoHit)
        put("catalog_hit", catalogHit)
        put("item_list_hit", itemListHit)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): BookDirectory = BookDirectory(
            book = (o.opt("book") as? JSONObject)?.let(BookDetail::fromJson),
            chapters = o.opt("chapters").asList { Chapter.fromJson(it.asObject()) },
            volumes = o.opt("volumes").asList { BookVolume.fromJson(it.asObject()) },
            bookInfoMd5 = o.opt("book_info_md5").asString(),
            catalogMd5 = o.opt("catalog_md5").asString(),
            itemListMd5 = o.opt("item_list_md5").asString(),
            bookInfoHit = o.opt("book_info_hit").asBoolean(),
            catalogHit = o.opt("catalog_hit").asBoolean(),
            itemListHit = o.opt("item_list_hit").asBoolean(),
        )
    }
}

/** BookVolume 是目录分卷（catalog_data 一条，出版书有、网文为 null）。 */
data class BookVolume(
    val catalogId: String = "",
    val title: String = "",
    val itemIds: List<String> = emptyList(),
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("catalog_id", catalogId)
        put("title", title)
        put("item_ids", JSONArray(itemIds))
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): BookVolume = BookVolume(
            catalogId = o.opt("catalog_id").asString(),
            title = o.opt("title").asString(),
            itemIds = o.opt("item_ids").asList { it.asString() },
        )
    }
}

/** CategoryPage 是一个分类落地页及其筛选项。 */
data class CategoryPage(
    val categoryId: String = "",
    val categoryName: String = "",
    val description: String = "",
    val filters: List<FilterGroup> = emptyList(),
    /**
     * Tabs 是受众标签页（全部、男生、女生），每个 Value 是标签页类型编号；
     * DefaultTab 是页面打开时所在的标签页类型。
     */
    val tabs: List<FilterOption> = emptyList(),
    val defaultTab: Int = 0,
    val items: List<SeriesSummary> = emptyList(),
    val hasMore: Boolean = false,
    /** NextOffset 是下一页的偏移量，即 LandingOptions.Cursor 的值。 */
    val nextOffset: Int = 0,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("category_id", categoryId)
        put("category_name", categoryName)
        put("description", description)
        put("filters", JSONArray(filters.map { it.toJson() }))
        put("tabs", JSONArray(tabs.map { it.toJson() }))
        put("default_tab", defaultTab)
        put("items", JSONArray(items.map { it.toJson() }))
        put("has_more", hasMore)
        put("next_offset", nextOffset)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): CategoryPage = CategoryPage(
            categoryId = o.opt("category_id").asString(),
            categoryName = o.opt("category_name").asString(),
            description = o.opt("description").asString(),
            filters = o.opt("filters").asList { FilterGroup.fromJson(it.asObject()) },
            tabs = o.opt("tabs").asList { FilterOption.fromJson(it.asObject()) },
            defaultTab = o.opt("default_tab").asInt(),
            items = o.opt("items").asList { SeriesSummary.fromJson(it.asObject()) },
            hasMore = o.opt("has_more").asBoolean(),
            nextOffset = o.opt("next_offset").asInt(),
        )
    }
}

/**
 * Chapter 是目录里的一章（directory/all_items 的 item_data_list 一条）。
 * Title 原样展示，禁止用列表序号合成「第N章」（书内编号与位置
 * 经常不一致，2026-12-20 探针实证）。
 */
data class Chapter(
    val itemId: String = "",
    val title: String = "",
    val volumeName: String = "",
    val wordNumber: Int = 0,
    /**
     * ContentMD5 / Version 是正文缓存失效键：任一变化才需重拉正文。
     * Version 同时是段评 idea/list 的 item_version 必填参数
     * （不带回 101003，2026-12-23 实测）。
     */
    val contentMd5: String = "",
    val version: String = "",
    /** FirstPassTime 是 first_pass_time（Unix 秒）。 */
    val firstPassTime: Long = 0L,
    val chapterType: Int = 0,
    /**
     * NeedUnlock 只是信息角标：need_unlock 章匿名正文可读已实证，
     * 不得据此禁用点击或显示付费墙。
     */
    val needUnlock: Boolean = false,
    val isReview: Boolean = false,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("item_id", itemId)
        put("title", title)
        put("volume_name", volumeName)
        put("word_number", wordNumber)
        put("content_md5", contentMd5)
        put("version", version)
        put("first_pass_time", firstPassTime)
        put("chapter_type", chapterType)
        put("need_unlock", needUnlock)
        put("is_review", isReview)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): Chapter = Chapter(
            itemId = o.opt("item_id").asString(),
            title = o.opt("title").asString(),
            volumeName = o.opt("volume_name").asString(),
            wordNumber = o.opt("word_number").asInt(),
            contentMd5 = o.opt("content_md5").asString(),
            version = o.opt("version").asString(),
            firstPassTime = o.opt("first_pass_time").asLong(),
            chapterType = o.opt("chapter_type").asInt(),
            needUnlock = o.opt("need_unlock").asBoolean(),
            isReview = o.opt("is_review").asBoolean(),
        )
    }
}

/**
 * ChapterContent 是一章小说的正文，已经解密并解压。
 * HTML 是服务端给的章节 HTML（<article> 包裹，段落是 <blk> 元素），
 * Paragraphs 是从中按顺序抽出的纯文本段落，供不想解析 HTML 的调用方直接排版。
 */
data class ChapterContent(
    val bookId: String = "",
    val itemId: String = "",
    val title: String = "",
    val html: String = "",
    val paragraphs: List<String> = emptyList(),
    /**
     * CryptStatus 是 reader/full 的 crypt_status：0 正常加密下发，
     * 2 表示内容键未注册/绑定失效（正文为 "Invalid"，SDK 已自愈
     * 重注册重试后才返回成功；成功结果里通常为 0）。
     */
    val cryptStatus: Int = 0,
    /** CompressStatus 是 compress_status（压缩形态标记，原样透传）。 */
    val compressStatus: Int = 0,
    /**
     * FreeParaCount / ParaCount 是 free_para_nums / paragraphs_num：
     * 免费段数小于总段数是试读截断的防御信号（匿名实测恒相等，
     * 不得据此预设付费墙文案）。
     */
    val freeParaCount: Int = 0,
    val paraCount: Int = 0,
    /** KeyVersion 是 key_version（内容键版本，原样透传）。 */
    val keyVersion: Int = 0,
    /**
     * AuthorSpeak 是正文内嵌的作者有话说（author_speak），
     * 独立端点 ugc/item/author/speak 匿名恒空，只用这份。
     */
    val authorSpeak: String = "",
    /**
     * PrevItemID / NextItemID 是 novel_data 的 pre_item_id /
     * next_item_id（翻章校验；目录顺序仍以 BookDirectory 为准）。
     */
    val prevItemId: String = "",
    val nextItemId: String = "",
    /**
     * Order / RealChapterOrder 是 novel_data 的 order /
     * real_chapter_order（书内章节序，非列表位置）。
     */
    val order: Int = 0,
    val realChapterOrder: Int = 0,
    val progressRate: Double = 0.0,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("book_id", bookId)
        put("item_id", itemId)
        put("title", title)
        put("html", html)
        put("paragraphs", JSONArray(paragraphs))
        put("crypt_status", cryptStatus)
        put("compress_status", compressStatus)
        put("free_para_count", freeParaCount)
        put("para_count", paraCount)
        put("key_version", keyVersion)
        put("author_speak", authorSpeak)
        put("prev_item_id", prevItemId)
        put("next_item_id", nextItemId)
        put("order", order)
        put("real_chapter_order", realChapterOrder)
        put("progress_rate", progressRate)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): ChapterContent = ChapterContent(
            bookId = o.opt("book_id").asString(),
            itemId = o.opt("item_id").asString(),
            title = o.opt("title").asString(),
            html = o.opt("html").asString(),
            paragraphs = o.opt("paragraphs").asList { it.asString() },
            cryptStatus = o.opt("crypt_status").asInt(),
            compressStatus = o.opt("compress_status").asInt(),
            freeParaCount = o.opt("free_para_count").asInt(),
            paraCount = o.opt("para_count").asInt(),
            keyVersion = o.opt("key_version").asInt(),
            authorSpeak = o.opt("author_speak").asString(),
            prevItemId = o.opt("prev_item_id").asString(),
            nextItemId = o.opt("next_item_id").asString(),
            order = o.opt("order").asInt(),
            realChapterOrder = o.opt("real_chapter_order").asInt(),
            progressRate = o.opt("progress_rate").asDouble(),
        )
    }
}

/**
 * ChapterSummary 是目录「详细（显示摘要）」模式的一章摘要
 * （reader/item_summary/mget/v1/ 的 summary_item_data 一条，
 * 官方 CatalogAigcHelper 以 100 章/批拉取；2026-12-26 匿名实测
 * code=0、每章约 300 字、返回顺序与请求顺序无关、按 ItemID 对齐）。
 * IsReview 为真时官方不展示该摘要（审核中），调用方应同样隐藏。
 */
data class ChapterSummary(
    val itemId: String = "",
    val summary: String = "",
    val isReview: Boolean = false,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("item_id", itemId)
        put("summary", summary)
        put("is_review", isReview)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): ChapterSummary = ChapterSummary(
            itemId = o.opt("item_id").asString(),
            summary = o.opt("summary").asString(),
            isReview = o.opt("is_review").asBoolean(),
        )
    }
}

/**
 * CommentImage 是评论/剧评/书评里的一张附图（表情包贴纸或配图，官方
 * SaaSComment 的 image_data）：URL 是列表展示用的缩略图（commentapi
 * 的 image_data_list.image_data[].web_uri，300 宽；小说 ugc 的
 * image_data[].web_uri / image_url[] 同口径），FullURL 是点开看大图
 * 的原图（expand_web_url / expand_image_url[]，缺失时与 URL 相同）。
 * 两者都是带签名的 .heic 链接（有过期时间），Width/Height 是原图
 * 尺寸，服务端给了才填（小说 ugc 实测为 0）。纯贴纸评论正文为空、
 * 只有 Images，调用方不能按 Text 为空丢弃整条。
 */
data class CommentImage(
    val url: String = "",
    val fullUrl: String = "",
    val width: Int = 0,
    val height: Int = 0,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("url", url)
        put("full_url", fullUrl)
        put("width", width)
        put("height", height)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): CommentImage = CommentImage(
            url = o.opt("url").asString(),
            fullUrl = o.opt("full_url").asString(),
            width = o.opt("width").asInt(),
            height = o.opt("height").asInt(),
        )
    }
}

/**
 * CommentItem 是评论/弹幕一体流（comment_type 20）里的一条。
 * Text 是正文，OffsetMs 是它在分集时间轴上的毫秒位置（弹幕形态），
 * DiggCount 是点赞数（评论形态按它降序排列）。上游不下发昵称和头像，
 * 只有 UserID；显示名由调用方按需生成（例如「剧友」加 UserID 后 4 位）。
 */
data class CommentItem(
    val text: String = "",
    val userId: String = "",
    val diggCount: Long = 0L,
    val offsetMs: Long = 0L,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("text", text)
        put("user_id", userId)
        put("digg_count", diggCount)
        put("offset_ms", offsetMs)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): CommentItem = CommentItem(
            text = o.opt("text").asString(),
            userId = o.opt("user_id").asString(),
            diggCount = o.opt("digg_count").asLong(),
            offsetMs = o.opt("offset_ms").asLong(),
        )
    }
}

/**
 * CommentPage 是 comment/list 的一个时间窗口。Cursor 是服务端给出的
 * 同窗口续页游标；NextStartMs 是下一窗口的起始毫秒，调用方把它和
 * Cursor 一起传回 CommentOptions 即可继续翻页。ReportedCount 是
 * 服务端在游标里自报的弹幕总数，匿名身份实际下发的条数可能少于它；
 * 游标里没有这个数时为 0。
 */
data class CommentPage(
    val items: List<CommentItem> = emptyList(),
    val cursor: String = "",
    val nextStartMs: Long = 0L,
    val hasMore: Boolean = false,
    val reportedCount: Int = 0,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("items", JSONArray(items.map { it.toJson() }))
        put("cursor", cursor)
        put("next_start_ms", nextStartMs)
        put("has_more", hasMore)
        put("reported_count", reportedCount)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): CommentPage = CommentPage(
            items = o.opt("items").asList { CommentItem.fromJson(it.asObject()) },
            cursor = o.opt("cursor").asString(),
            nextStartMs = o.opt("next_start_ms").asLong(),
            hasMore = o.opt("has_more").asBoolean(),
            reportedCount = o.opt("reported_count").asInt(),
        )
    }
}

/**
 * CommentPanelItem 是官方评论面板流里的一条评论：带评论 id、作者昵称与
 * 头像、点赞数、回复数与发布时间（CreateTimestamp，Unix 秒，UI 据此
 * 做相对时间分档）。与 CommentItem（弹幕流派生，无昵称/头像、服务端
 * 采样）是两条不同的流，见 Client.CommentPanelList。
 * 回复流条目（CommentReplyList / SeriesReviewReplies）另带被回指认：
 * ReplyToCommentID 是根评论 id，ReplyToReplyID 是被回的具体回复 id
 * （二级为空、三级非空，三级之间互回也平铺在同一三级列表），
 * ReplyToUserID/ReplyToNickname 是被回者（reply_to_user_info，
 * 二级为空对象故为空串）。ReplyCount 是该条下挂的下一层回复数，
 * >0 时可用本条 id 再调一次回复流取三级（见 SeriesReviewReplies）。
 */
data class CommentPanelItem(
    val id: String = "",
    val text: String = "",
    val userId: String = "",
    val nickname: String = "",
    val avatar: String = "",
    val diggCount: Long = 0L,
    val replyCount: Long = 0L,
    val createTimestamp: Long = 0L,
    val offsetMs: Long = 0L,
    val replyToCommentId: String = "",
    val replyToReplyId: String = "",
    val replyToUserId: String = "",
    val replyToNickname: String = "",
    /**
     * Images 是附图/表情包贴纸（common.content.image_data_list），
     * 纯贴纸评论 Text 为空、只有这一项。
     */
    val images: List<CommentImage> = emptyList(),
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("id", id)
        put("text", text)
        put("user_id", userId)
        put("nickname", nickname)
        put("avatar", avatar)
        put("digg_count", diggCount)
        put("reply_count", replyCount)
        put("create_timestamp", createTimestamp)
        put("offset_ms", offsetMs)
        put("reply_to_comment_id", replyToCommentId)
        put("reply_to_reply_id", replyToReplyId)
        put("reply_to_user_id", replyToUserId)
        put("reply_to_nickname", replyToNickname)
        put("images", JSONArray(images.map { it.toJson() }))
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): CommentPanelItem = CommentPanelItem(
            id = o.opt("id").asString(),
            text = o.opt("text").asString(),
            userId = o.opt("user_id").asString(),
            nickname = o.opt("nickname").asString(),
            avatar = o.opt("avatar").asString(),
            diggCount = o.opt("digg_count").asLong(),
            replyCount = o.opt("reply_count").asLong(),
            createTimestamp = o.opt("create_timestamp").asLong(),
            offsetMs = o.opt("offset_ms").asLong(),
            replyToCommentId = o.opt("reply_to_comment_id").asString(),
            replyToReplyId = o.opt("reply_to_reply_id").asString(),
            replyToUserId = o.opt("reply_to_user_id").asString(),
            replyToNickname = o.opt("reply_to_nickname").asString(),
            images = o.opt("images").asList { CommentImage.fromJson(it.asObject()) },
        )
    }
}

/**
 * CommentPanelPage 是评论面板流的一页。Cursor 传回
 * PanelCommentOptions 继续翻页，HasMore 为假即到底。Total 是
 * need_count 请求回的评论总数，服务端未给时为 0。
 */
data class CommentPanelPage(
    val items: List<CommentPanelItem> = emptyList(),
    val cursor: String = "",
    val hasMore: Boolean = false,
    val total: Int = 0,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("items", JSONArray(items.map { it.toJson() }))
        put("cursor", cursor)
        put("has_more", hasMore)
        put("total", total)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): CommentPanelPage = CommentPanelPage(
            items = o.opt("items").asList { CommentPanelItem.fromJson(it.asObject()) },
            cursor = o.opt("cursor").asString(),
            hasMore = o.opt("has_more").asBoolean(),
            total = o.opt("total").asInt(),
        )
    }
}

/**
 * ContentKey 是受保护播放模型的 CENC（cenc-aes-ctr）内容密钥，
 * 由 sdk.ContentKey 还原。
 */
data class ContentKey(
    /**
     * Hex 是 16 字节 AES 密钥的小写十六进制形式，
     * 即 ffmpeg 的 -decryption_key 和播放器的 ClearKey 配置接受的形式。
     */
    val key: String = "",
    /** Version 是播放器在密钥旁读取的方案标记。 */
    val version: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("key", key)
        put("version", version)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): ContentKey = ContentKey(
            key = o.opt("key").asString(),
            version = o.opt("version").asString(),
        )
    }
}

/**
 * ContentType 是视频的 content_type，
 * 取自 com.dragon.read.rpc.model.VideoContentType。
 * 官方 App 的枚举混用小数值和从 1000 起的一段数值；这里两者都复现。
 */
@JvmInline
value class ContentType(val value: Int) {
    companion object {
        val UNKNOWN = ContentType(0)
        /** 真人短剧 */
        val SHORT_SERIES = ContentType(1)
        /** 场景剧 */
        val SCENE_PLAY = ContentType(2)
        /** 专家荐书 */
        val EXPERT_RECOMMEND = ContentType(3)
        /** PPT 荐书 */
        val PPT_RECOMMEND = ContentType(4)
        /** 电影 */
        val MOVIE = ContentType(5)
        /** 电视剧 */
        val TELE_PLAY = ContentType(6)
        /** 短剧 */
        val SHORT_PLAY = ContentType(7)
        /** 投放素材 */
        val DROP_MATERIAL = ContentType(1000)
        /** PUGC */
        val PUGC = ContentType(1001)
        /** 虚拍短剧 */
        val UNREAL_SHORT_PLAY = ContentType(1002)
        /** 合集 */
        val ALBUM = ContentType(1003)
        /** 漫剧（动态漫） */
        val MOTION_COMIC = ContentType(1004)
    }
}

/** Danmaku 是一条弹幕。它不带发送者的身份。 */
data class Danmaku(
    val id: String = "",
    val text: String = "",
    /** OffsetMS 是弹幕在分集里出现的时间，单位毫秒。 */
    val offsetMs: Long = 0L,
    /** CreatedAt 是发送时间。 */
    val createdAt: String = "",
    /** Likes 是点赞数；PlusOnes 是其他观众跟发 "+1" 的次数。 */
    val likes: Long = 0L,
    val plusOnes: Long = 0L,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("id", id)
        put("text", text)
        put("offset_ms", offsetMs)
        put("created_at", createdAt)
        put("likes", likes)
        put("plus_ones", plusOnes)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): Danmaku = Danmaku(
            id = o.opt("id").asString(),
            text = o.opt("text").asString(),
            offsetMs = o.opt("offset_ms").asLong(),
            createdAt = o.opt("created_at").asString(),
            likes = o.opt("likes").asLong(),
            plusOnes = o.opt("plus_ones").asLong(),
        )
    }
}

/**
 * DanmakuPage 是一集弹幕的一页：服务端按播放时间划出的一段（2026-11-11
 * 实测为 30 秒）。
 */
data class DanmakuPage(
    /** Items 按出现时间排序。这一段没有弹幕时为空，但 HasMore 仍可能为真。 */
    val items: List<Danmaku> = emptyList(),
    /** StartMS 和 EndMS 是这一页覆盖的播放时间，单位毫秒。 */
    val startMs: Long = 0L,
    val endMs: Long = 0L,
    /**
     * Total 是服务端统计的本集弹幕总数，服务端给出时才有（有些设备拿不到）。
     * 服务端只下发其中精选的一部分，所以它通常远大于能取到的条数。
     */
    val total: Long = 0L,
    val hasMore: Boolean = false,
    val cursor: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("items", JSONArray(items.map { it.toJson() }))
        put("start_ms", startMs)
        put("end_ms", endMs)
        put("total", total)
        put("has_more", hasMore)
        put("cursor", cursor)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): DanmakuPage = DanmakuPage(
            items = o.opt("items").asList { Danmaku.fromJson(it.asObject()) },
            startMs = o.opt("start_ms").asLong(),
            endMs = o.opt("end_ms").asLong(),
            total = o.opt("total").asLong(),
            hasMore = o.opt("has_more").asBoolean(),
            cursor = o.opt("cursor").asString(),
        )
    }
}

/**
 * Device 是匿名身份出示的手机。注册请求体、
 * 每个请求的设备参数和 User-Agent 都描述它，所以一个设备 id 始终对应一个机型。
 */
data class Device(
    /**
     * Brand 是 device_brand，也是制造商（"Xiaomi"）；Model 是机型代号，
     * 作为 device_type、device_model 发送，也写进 User-Agent（"23127PN0CC"）。
     */
    val brand: String = "",
    val model: String = "",
    /**
     * OSVersion 是 Android 版本（"14"），OSAPI 是其 API 级别（34），
     * Build 是 User-Agent 携带的构建 id（"UKQ1.230804.001"）。
     */
    val osVersion: String = "",
    val osApi: Int = 0,
    val build: String = "",
    /**
     * Resolution 是 "height*width"，单位是像素；DPI 是屏幕密度，
     * 单位是每英寸点数。
     */
    val resolution: String = "",
    val dpi: Int = 0,
    /** Pad 让设备以平板身份出现（dragon_device_type=pad）。 */
    val pad: Boolean = false,
    /** Channel 是 App 构建上报的分发渠道（"xiaomi_8662_64" 来自小米应用商店）。 */
    val channel: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("brand", brand)
        put("model", model)
        put("os_version", osVersion)
        put("os_api", osApi)
        put("build", build)
        put("resolution", resolution)
        put("dpi", dpi)
        put("pad", pad)
        put("channel", channel)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): Device = Device(
            brand = o.opt("brand").asString(),
            model = o.opt("model").asString(),
            osVersion = o.opt("os_version").asString(),
            osApi = o.opt("os_api").asInt(),
            build = o.opt("build").asString(),
            resolution = o.opt("resolution").asString(),
            dpi = o.opt("dpi").asInt(),
            pad = o.opt("pad").asBoolean(),
            channel = o.opt("channel").asString(),
        )
    }
}

/** Episode 是一个公开列出的分集。Number 对调用方从 1 开始。 */
data class Episode(
    val id: String = "",
    val seriesId: String = "",
    val number: Int = 0,
    val title: String = "",
    val durationMs: Long = 0L,
    /** 服务端禁止播放该分集时，Playable 为 false（video_list[].disable_play）。 */
    val playable: Boolean = false,
    /** Vertical 标记竖屏画幅的分集。 */
    val vertical: Boolean = false,
    /** IsNew 标记本次更新中发布的分集。 */
    val isNew: Boolean = false,
    /** CoverURL 是分集剧照；CoverExpiresAt 是它的签名过期时间。 */
    val coverUrl: String = "",
    val coverExpiresAt: String = "",
    /** ContentType 与 Series.ContentType 是同一枚举。 */
    val contentType: ContentType = ContentType(0),
    /** CommentCount 和 DiggCount 是分集的计数。 */
    val commentCount: Long = 0L,
    val diggCount: Long = 0L,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("id", id)
        put("series_id", seriesId)
        put("number", number)
        put("title", title)
        put("duration_ms", durationMs)
        put("playable", playable)
        put("vertical", vertical)
        put("is_new", isNew)
        put("cover_url", coverUrl)
        put("cover_expires_at", coverExpiresAt)
        put("content_type", contentType.value)
        put("comment_count", commentCount)
        put("digg_count", diggCount)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): Episode = Episode(
            id = o.opt("id").asString(),
            seriesId = o.opt("series_id").asString(),
            number = o.opt("number").asInt(),
            title = o.opt("title").asString(),
            durationMs = o.opt("duration_ms").asLong(),
            playable = o.opt("playable").asBoolean(),
            vertical = o.opt("vertical").asBoolean(),
            isNew = o.opt("is_new").asBoolean(),
            coverUrl = o.opt("cover_url").asString(),
            coverExpiresAt = o.opt("cover_expires_at").asString(),
            contentType = ContentType(o.opt("content_type").asInt()),
            commentCount = o.opt("comment_count").asLong(),
            diggCount = o.opt("digg_count").asLong(),
        )
    }
}

/** FilterGroup 是一个筛选维度（状态、排序、子分类、篇幅）。 */
data class FilterGroup(
    /** Key 是该组设置的查询参数，例如 sort_by。 */
    val key: String = "",
    val options: List<FilterOption> = emptyList(),
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("key", key)
        put("options", JSONArray(options.map { it.toJson() }))
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): FilterGroup = FilterGroup(
            key = o.opt("key").asString(),
            options = o.opt("options").asList { FilterOption.fromJson(it.asObject()) },
        )
    }
}

/** FilterOption 是分类页上的一个可选值。 */
data class FilterOption(
    /** Name 是显示的标签；Value 是查询选中它时发送的值。 */
    val name: String = "",
    val value: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("name", name)
        put("value", value)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): FilterOption = FilterOption(
            name = o.opt("name").asString(),
            value = o.opt("value").asString(),
        )
    }
}

/**
 * FilterRow 是短剧筛选页的一个选择行。Key 是该行的 select_items 键（genre、
 * category_dim_theme、category_dim_role、category_dim_epoch、sort、gender、
 * online_time、creation_status）；选项的 Value 是查询所选的值。
 * 有哪些行取决于 genre。
 */
data class FilterRow(
    val key: String = "",
    val name: String = "",
    val options: List<FilterOption> = emptyList(),
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("key", key)
        put("name", name)
        put("options", JSONArray(options.map { it.toJson() }))
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): FilterRow = FilterRow(
            key = o.opt("key").asString(),
            name = o.opt("name").asString(),
            options = o.opt("options").asList { FilterOption.fromJson(it.asObject()) },
        )
    }
}

/** GuessDrama 是 506 里 507 子 cell 的一部短剧。 */
data class GuessDrama(
    val seriesId: String = "",
    val title: String = "",
    /** Cover 是 507 下发的 .heic 封面（带签名的 fqnovelpic 链接，有过期时间）。 */
    val cover: String = "",
    /** RecText 是服务端原样下发的热度文案，如「7368万热度」，直接展示。 */
    val recText: String = "",
    val score: String = "",
    /** EpisodeCount 是集数；0 表示待上线（与 content_type=1007 同义）。 */
    val episodeCount: Int = 0,
    /** Tags 是 category_schema 拆出的标签，App 取前 3 个展示。 */
    val tags: List<String> = emptyList(),
    /** ContentType 是 507 的内容类型：1 真人剧、1004 漫剧、1007 待上线。 */
    val contentType: Int = 0,
    /** Vertical 是竖屏剧：封面高比 3:4；横屏剧封面宽比 4:3。 */
    val vertical: Boolean = false,
    /** Upcoming 是待上线（集数为 0 或 content_type=1007）。 */
    val upcoming: Boolean = false,
    /** FallbackCover 是批量详情取到的 JPEG 封面：.heic 在真机上解不出来时兜底用。 */
    val fallbackCover: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("series_id", seriesId)
        put("title", title)
        put("cover", cover)
        put("rec_text", recText)
        put("score", score)
        put("episode_count", episodeCount)
        put("tags", JSONArray(tags))
        put("content_type", contentType)
        put("vertical", vertical)
        put("upcoming", upcoming)
        put("fallback_cover", fallbackCover)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): GuessDrama = GuessDrama(
            seriesId = o.opt("series_id").asString(),
            title = o.opt("title").asString(),
            cover = o.opt("cover").asString(),
            recText = o.opt("rec_text").asString(),
            score = o.opt("score").asString(),
            episodeCount = o.opt("episode_count").asInt(),
            tags = o.opt("tags").asList { it.asString() },
            contentType = o.opt("content_type").asInt(),
            vertical = o.opt("vertical").asBoolean(),
            upcoming = o.opt("upcoming").asBoolean(),
            fallbackCover = o.opt("fallback_cover").asString(),
        )
    }
}

/** GuessImage 是图文帖的一张配图（img-list 的 datas[] 一项）。 */
data class GuessImage(
    /** URL 是配图地址（datas[].web_url，签名的 .heic）。 */
    val url: String = "",
    /**
     * FallbackURL 是同一张图的 datas[].web_uri（未签名 TOS 对象键），
     * .heic 解不出来时兜底用，空表示没有。
     */
    val fallbackUrl: String = "",
    /** Width/Height 是原图尺寸（datas[].width/height，接口给了才填）。 */
    val width: Int = 0,
    val height: Int = 0,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("url", url)
        put("fallback_url", fallbackUrl)
        put("width", width)
        put("height", height)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): GuessImage = GuessImage(
            url = o.opt("url").asString(),
            fallbackUrl = o.opt("fallback_url").asString(),
            width = o.opt("width").asInt(),
            height = o.opt("height").asInt(),
        )
    }
}

/** GuessMember 是帖子里的一部剧。 */
data class GuessMember(
    val seriesId: String = "",
    val title: String = "",
    /** EpisodeCount 是集数。 */
    val episodeCount: Int = 0,
    /** Cover 是批量详情取到的封面（JPEG）。 */
    val cover: String = "",
    /** Heat 是详情里的原始热度分（批量详情给了才填）。 */
    val heat: Long = 0L,
    /**
     * Category 是分类副标题（批量详情 secondary_infos 中 data_type=3
     * 的前两项以「·」连接，如「奇幻·系统」）；待上线成员常为空。
     */
    val category: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("series_id", seriesId)
        put("title", title)
        put("episode_count", episodeCount)
        put("cover", cover)
        put("heat", heat)
        put("category", category)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): GuessMember = GuessMember(
            seriesId = o.opt("series_id").asString(),
            title = o.opt("title").asString(),
            episodeCount = o.opt("episode_count").asInt(),
            cover = o.opt("cover").asString(),
            heat = o.opt("heat").asLong(),
            category = o.opt("category").asString(),
        )
    }
}

/**
 * GuessPost 是 plan 首屏 506 格里的一篇 557 图文帖（post_type=22）：
 * 标题、正文（按 skeleton 顺序）、配图、帖子里的剧。作者、点赞数、
 * 评论数接口里没有，不造假、不展示。504 剧单广场帖（cell/change 展
 * 开的全局池）不再经此返回。
 */
data class GuessPost(
    val postId: String = "",
    val title: String = "",
    /** Cover 是帖子的第一张 img-list 配图（.heic），剧单卡的封面就用它。 */
    val cover: String = "",
    /**
     * FallbackCover 是同一张配图的未签名 bytedance 原图链接（datas[0].web_uri）：
     * .heic 在真机上解不出来时兜底用，空表示没有。
     */
    val fallbackCover: String = "",
    /**
     * Images 是帖子全部配图，按 img-list 的 datas[] 原序；详情页轮播用。
     * 实测一篇帖子一个 img-list 素材、datas[] 1–12 张，尺寸在每项的
     * width/height（素材顶层恒为 0）。Cover/FallbackCover 即 Images[0]。
     */
    val images: List<GuessImage> = emptyList(),
    /**
     * Segments 是正文段落，按 skeleton 里的出现顺序：文字段与配图交错。
     * img-list 在此按 datas[] 展开成逐张 image 段，与 Images 同序。
     */
    val segments: List<GuessSegment> = emptyList(),
    /** Members 是帖子里的剧（series_card_id 批量换详情后），按帖子里的出现顺序。 */
    val members: List<GuessMember> = emptyList(),
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("post_id", postId)
        put("title", title)
        put("cover", cover)
        put("fallback_cover", fallbackCover)
        put("images", JSONArray(images.map { it.toJson() }))
        put("segments", JSONArray(segments.map { it.toJson() }))
        put("members", JSONArray(members.map { it.toJson() }))
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): GuessPost = GuessPost(
            postId = o.opt("post_id").asString(),
            title = o.opt("title").asString(),
            cover = o.opt("cover").asString(),
            fallbackCover = o.opt("fallback_cover").asString(),
            images = o.opt("images").asList { GuessImage.fromJson(it.asObject()) },
            segments = o.opt("segments").asList { GuessSegment.fromJson(it.asObject()) },
            members = o.opt("members").asList { GuessMember.fromJson(it.asObject()) },
        )
    }
}

/** GuessSegment 是帖子正文的一段：文字或配图。 */
data class GuessSegment(
    /** Kind 是段落类型："text" 文字、"image" 配图。 */
    val kind: String = "",
    /** Parts 是文字段的片段：普通文字与 #话题 交错，话题段橙色显示。 */
    val parts: List<GuessTextPart> = emptyList(),
    /**
     * URL 是配图的地址（img-list 的 web_url，.heic）。
     * FallbackURL 是同一张配图的未签名原图链接（datas[0].web_uri），.heic 解不出来时兜底用。
     * Width/Height 是原图尺寸（接口给了才填，供 App 按比例排版）。
     */
    val url: String = "",
    val fallbackUrl: String = "",
    val width: Int = 0,
    val height: Int = 0,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("kind", kind)
        put("parts", JSONArray(parts.map { it.toJson() }))
        put("url", url)
        put("fallback_url", fallbackUrl)
        put("width", width)
        put("height", height)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): GuessSegment = GuessSegment(
            kind = o.opt("kind").asString(),
            parts = o.opt("parts").asList { GuessTextPart.fromJson(it.asObject()) },
            url = o.opt("url").asString(),
            fallbackUrl = o.opt("fallback_url").asString(),
            width = o.opt("width").asInt(),
            height = o.opt("height").asInt(),
        )
    }
}

/** GuessTextPart 是文字段里的一个片段。 */
data class GuessTextPart(
    val text: String = "",
    /** Topic 是 #话题：橙色显示，v1 不做点开动作。 */
    val topic: Boolean = false,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("text", text)
        put("topic", topic)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): GuessTextPart = GuessTextPart(
            text = o.opt("text").asString(),
            topic = o.opt("topic").asBoolean(),
        )
    }
}

/**
 * GuessYouLike 是详情页「猜你喜欢」区的一轮取回：plan（from=
 * detail_page_more_related + extra_params）取 506 格（507 短剧与
 * 557 图文帖混排），首轮再 cell/change 按官方 offset/session 线程
 * 拉一轮；续拉只走 cell/change 线程推进，has_more=false 即停。
 * Posts 只在
 * 首轮出现（plan 首屏的 557，整会话只拉一次，不重复请求）；Dramas
 * 是首轮 plan 的 507（按原序在前）加本轮 cell/change 新出的 507。
 * Order 是首轮混排顺序："d:<series_id>" 短剧、"p:<post_id>" 图文帖，
 * 按 plan 的 506 cell_data 原序，其后追加本轮 cell/change 新出的
 * 短剧；续拉轮次为空。推荐位每次轮换，不缓存。
 */
data class GuessYouLike(
    val dramas: List<GuessDrama> = emptyList(),
    val posts: List<GuessPost> = emptyList(),
    /**
     * HasMore 是本轮之后服务端是否还有续拉内容（cell/change 的
     * has_more；首轮 plan 格 has_more=false 但扩池续拉仍有内容时
     * 也为 true）。App 以它判耗尽，不能只看本轮有没有新短剧：
     * offset 前进的轮次可能整轮是已见/帖子，0 新不等于池尽。
     */
    val hasMore: Boolean = false,
    /** Order 是首轮混排顺序（见上）；续拉轮次为空。 */
    val order: List<String> = emptyList(),
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("dramas", JSONArray(dramas.map { it.toJson() }))
        put("posts", JSONArray(posts.map { it.toJson() }))
        put("has_more", hasMore)
        put("order", JSONArray(order))
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): GuessYouLike = GuessYouLike(
            dramas = o.opt("dramas").asList { GuessDrama.fromJson(it.asObject()) },
            posts = o.opt("posts").asList { GuessPost.fromJson(it.asObject()) },
            hasMore = o.opt("has_more").asBoolean(),
            order = o.opt("order").asList { it.asString() },
        )
    }
}

/**
 * HotBoard 是一个热榜。作品榜（短剧热搜榜、漫剧热搜榜、短剧新剧榜）填充 Items；
 * 热点话题榜填充 Topics。出现哪些榜单因调用而异。
 */
data class HotBoard(
    val name: String = "",
    val items: List<HotItem> = emptyList(),
    val topics: List<HotTopic> = emptyList(),
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("name", name)
        put("items", JSONArray(items.map { it.toJson() }))
        put("topics", JSONArray(topics.map { it.toJson() }))
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): HotBoard = HotBoard(
            name = o.opt("name").asString(),
            items = o.opt("items").asList { HotItem.fromJson(it.asObject()) },
            topics = o.opt("topics").asList { HotTopic.fromJson(it.asObject()) },
        )
    }
}

/** HotItem 是热榜上的一部作品，按榜单顺序排列。 */
data class HotItem(
    /** Position 是在榜单上的名次，从 1 开始。 */
    val position: Int = 0,
    val seriesId: String = "",
    val title: String = "",
    val coverUrl: String = "",
    val coverExpiresAt: String = "",
    val episodeCount: Int = 0,
    val contentType: ContentType = ContentType(0),
    /**
     * SearchScore 是榜单自己的数值（"355万热搜值"，有时带 "·第1季"）；
     * Heat 是作品的总热度（"4102万热度"）。
     */
    val searchScore: String = "",
    val heat: String = "",
    /** Tag 是角标，例如新剧。 */
    val tag: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("position", position)
        put("series_id", seriesId)
        put("title", title)
        put("cover_url", coverUrl)
        put("cover_expires_at", coverExpiresAt)
        put("episode_count", episodeCount)
        put("content_type", contentType.value)
        put("search_score", searchScore)
        put("heat", heat)
        put("tag", tag)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): HotItem = HotItem(
            position = o.opt("position").asInt(),
            seriesId = o.opt("series_id").asString(),
            title = o.opt("title").asString(),
            coverUrl = o.opt("cover_url").asString(),
            coverExpiresAt = o.opt("cover_expires_at").asString(),
            episodeCount = o.opt("episode_count").asInt(),
            contentType = ContentType(o.opt("content_type").asInt()),
            searchScore = o.opt("search_score").asString(),
            heat = o.opt("heat").asString(),
            tag = o.opt("tag").asString(),
        )
    }
}

/** HotSearch 是查询前的搜索页：猜你想搜一行，以及其下的热榜。 */
data class HotSearch(
    val guesses: List<HotItem> = emptyList(),
    val boards: List<HotBoard> = emptyList(),
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("guesses", JSONArray(guesses.map { it.toJson() }))
        put("boards", JSONArray(boards.map { it.toJson() }))
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): HotSearch = HotSearch(
            guesses = o.opt("guesses").asList { HotItem.fromJson(it.asObject()) },
            boards = o.opt("boards").asList { HotBoard.fromJson(it.asObject()) },
        )
    }
}

/** HotTopic 是热点话题榜的一项。Query 是它打开的搜索。 */
data class HotTopic(
    val id: String = "",
    val title: String = "",
    val query: String = "",
    val heat: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("id", id)
        put("title", title)
        put("query", query)
        put("heat", heat)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): HotTopic = HotTopic(
            id = o.opt("id").asString(),
            title = o.opt("title").asString(),
            query = o.opt("query").asString(),
            heat = o.opt("heat").asString(),
        )
    }
}

/**
 * InfoKind 是 secondary_infos[].data_type，
 * 取自 com.dragon.read.rpc.model.SecondaryInfoDataType。
 */
@JvmInline
value class InfoKind(val value: Int) {
    companion object {
        /** InfoSeasonOrder 是 "第 N 季" 那一行（实测值为 0）。 */
        val SEASON_ORDER = InfoKind(0)
        /** InfoRecommendReason 是推荐理由。 */
        val RECOMMEND_REASON = InfoKind(1)
        /** InfoRankScore 是榜单名次。 */
        val RANK_SCORE = InfoKind(2)
        /** InfoCategory 是分类标签，例如 "末世"（实测值为 3）。 */
        val CATEGORY = InfoKind(3)
        /** InfoScore 是用户评分。 */
        val SCORE = InfoKind(4)
        /** InfoAuthorName 是作者名。 */
        val AUTHOR_NAME = InfoKind(8)
        /** InfoTags 是标签列表。 */
        val TAGS = InfoKind(9)
        /** InfoCreationStatus 是连载中或已完结的说明。 */
        val CREATION_STATUS = InfoKind(11)
        /** InfoTwoActors 是演员行 "演员·A B"（实测值为 33）。 */
        val TWO_ACTORS = InfoKind(33)
        /** InfoPlotTag 是剧情标签。 */
        val PLOT_TAG = InfoKind(40)
    }
}

/** InfoRow 是 secondary_infos 的一项：详情页上带标签的一行。 */
data class InfoRow(
    val kind: InfoKind = InfoKind(0),
    val text: String = "",
    /** Schema 是该行打开的应用内链接（如果有）。 */
    val schema: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("kind", kind.value)
        put("text", text)
        put("schema", schema)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): InfoRow = InfoRow(
            kind = InfoKind(o.opt("kind").asInt()),
            text = o.opt("text").asString(),
            schema = o.opt("schema").asString(),
        )
    }
}

/**
 * NewRelease 是上新日历中的一部作品：已上线（Online），
 * 或已预告在 PublishAt 上线。
 */
data class NewRelease(
    val seriesId: String = "",
    val title: String = "",
    val description: String = "",
    val coverUrl: String = "",
    val coverExpiresAt: String = "",
    val episodeCount: Int = 0,
    /** 作品已上线时 Online 为 true；PublishAt 是预告作品的上线时间。 */
    val online: Boolean = false,
    val publishAt: String = "",
    val categories: List<String> = emptyList(),
    /**
     * 已上线的作品 Heat 形如 "378万热度"，预告作品形如 "159.7万人预约"；
     * Note 是预告文案（"预计10月26日上线"）。
     */
    val heat: String = "",
    val note: String = "",
    /**
     * Platform 是上游 video_platform：0=小说/有声书，1/2/3/4/5/1024=视频；
     * 只有带 subscribe_data 的条目才有值，无该行时为 -1（未知）。
     */
    val platform: Int = 0,
    /** ContentType 是上游 content_type：1=真人短剧，1004=漫剧。 */
    val contentType: Int = 0,
    /** BookExist 表示该条目同时存在书籍形态（多为有声书/小说信号）。 */
    val bookExist: Boolean = false,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("series_id", seriesId)
        put("title", title)
        put("description", description)
        put("cover_url", coverUrl)
        put("cover_expires_at", coverExpiresAt)
        put("episode_count", episodeCount)
        put("online", online)
        put("publish_at", publishAt)
        put("categories", JSONArray(categories))
        put("heat", heat)
        put("note", note)
        put("platform", platform)
        put("content_type", contentType)
        put("book_exist", bookExist)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): NewRelease = NewRelease(
            seriesId = o.opt("series_id").asString(),
            title = o.opt("title").asString(),
            description = o.opt("description").asString(),
            coverUrl = o.opt("cover_url").asString(),
            coverExpiresAt = o.opt("cover_expires_at").asString(),
            episodeCount = o.opt("episode_count").asInt(),
            online = o.opt("online").asBoolean(),
            publishAt = o.opt("publish_at").asString(),
            categories = o.opt("categories").asList { it.asString() },
            heat = o.opt("heat").asString(),
            note = o.opt("note").asString(),
            platform = o.opt("platform").asInt(),
            contentType = o.opt("content_type").asInt(),
            bookExist = o.opt("book_exist").asBoolean(),
        )
    }
}

/** NewReleasePage 是上新日历中的一天。 */
data class NewReleasePage(
    /**
     * Date 是本次返回的日期（YYYYMMDD）；Dates 是日历提供的日期，
     * 即今天前后各一周。
     */
    val date: String = "",
    val dates: List<String> = emptyList(),
    val items: List<NewRelease> = emptyList(),
    val hasMore: Boolean = false,
    val cursor: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("date", date)
        put("dates", JSONArray(dates))
        put("items", JSONArray(items.map { it.toJson() }))
        put("has_more", hasMore)
        put("cursor", cursor)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): NewReleasePage = NewReleasePage(
            date = o.opt("date").asString(),
            dates = o.opt("dates").asList { it.asString() },
            items = o.opt("items").asList { NewRelease.fromJson(it.asObject()) },
            hasMore = o.opt("has_more").asBoolean(),
            cursor = o.opt("cursor").asString(),
        )
    }
}

/** Novel 是短剧改编自的小说。 */
data class Novel(
    val bookId: String = "",
    /** Title 是小说本身的名称；ShortTitle 是它与短剧共用的名称。 */
    val title: String = "",
    val shortTitle: String = "",
    val status: NovelStatus = NovelStatus(0),
    val tags: List<String> = emptyList(),
    val reads: Long = 0L,
    val coverUrl: String = "",
    val coverExpiresAt: String = "",
    /** ShowAtEpisode 是播放器推荐该小说时所在的集数。 */
    val showAtEpisode: Int = 0,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("book_id", bookId)
        put("title", title)
        put("short_title", shortTitle)
        put("status", status.value)
        put("tags", JSONArray(tags))
        put("reads", reads)
        put("cover_url", coverUrl)
        put("cover_expires_at", coverExpiresAt)
        put("show_at_episode", showAtEpisode)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): Novel = Novel(
            bookId = o.opt("book_id").asString(),
            title = o.opt("title").asString(),
            shortTitle = o.opt("short_title").asString(),
            status = NovelStatus(o.opt("status").asInt()),
            tags = o.opt("tags").asList { it.asString() },
            reads = o.opt("reads").asLong(),
            coverUrl = o.opt("cover_url").asString(),
            coverExpiresAt = o.opt("cover_expires_at").asString(),
            showAtEpisode = o.opt("show_at_episode").asInt(),
        )
    }
}

/**
 * NovelComment 是小说书评/章评一条（ugc/novel_comment/{book,item}/v1/，
 * 2026-12-20 + 2026-12-23 匿名实测 code=0）。与短剧剧评
 * （SeriesReviews，commentapi 体系）是两套，勿混计数口径。
 */
data class NovelComment(
    val id: String = "",
    val groupId: String = "",
    val bookId: String = "",
    val itemId: String = "",
    val text: String = "",
    val score: Double = 0.0,
    val diggCount: Long = 0L,
    val replyCount: Long = 0L,
    val createTimestamp: Long = 0L,
    val userId: String = "",
    val userName: String = "",
    val userAvatar: String = "",
    val level: Int = 0,
    val serviceId: Int = 0,
    val replies: List<NovelCommentReply> = emptyList(),
    /**
     * Images 是附图/表情包贴纸（条目顶层 image_data，另有平行的
     * image_url/expand_image_url 数组，2026-12-25 样本实测）。
     */
    val images: List<CommentImage> = emptyList(),
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("id", id)
        put("group_id", groupId)
        put("book_id", bookId)
        put("item_id", itemId)
        put("text", text)
        put("score", score)
        put("digg_count", diggCount)
        put("reply_count", replyCount)
        put("create_timestamp", createTimestamp)
        put("user_id", userId)
        put("user_name", userName)
        put("user_avatar", userAvatar)
        put("level", level)
        put("service_id", serviceId)
        put("replies", JSONArray(replies.map { it.toJson() }))
        put("images", JSONArray(images.map { it.toJson() }))
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): NovelComment = NovelComment(
            id = o.opt("id").asString(),
            groupId = o.opt("group_id").asString(),
            bookId = o.opt("book_id").asString(),
            itemId = o.opt("item_id").asString(),
            text = o.opt("text").asString(),
            score = o.opt("score").asDouble(),
            diggCount = o.opt("digg_count").asLong(),
            replyCount = o.opt("reply_count").asLong(),
            createTimestamp = o.opt("create_timestamp").asLong(),
            userId = o.opt("user_id").asString(),
            userName = o.opt("user_name").asString(),
            userAvatar = o.opt("user_avatar").asString(),
            level = o.opt("level").asInt(),
            serviceId = o.opt("service_id").asInt(),
            replies = o.opt("replies").asList { NovelCommentReply.fromJson(it.asObject()) },
            images = o.opt("images").asList { CommentImage.fromJson(it.asObject()) },
        )
    }
}

/**
 * NovelCommentPage 是书评/章评一页。翻页把 NextOffset 填回
 * NovelCommentOptions.Offset；HasMore 为假即到底。ScoreCount /
 * Context 只在书评首页有（score_cnt 与平台原文案）。
 */
data class NovelCommentPage(
    val items: List<NovelComment> = emptyList(),
    val total: Long = 0L,
    val scoreCount: Long = 0L,
    val hasMore: Boolean = false,
    val nextOffset: Int = 0,
    val context: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("items", JSONArray(items.map { it.toJson() }))
        put("total", total)
        put("score_count", scoreCount)
        put("has_more", hasMore)
        put("next_offset", nextOffset)
        put("context", context)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): NovelCommentPage = NovelCommentPage(
            items = o.opt("items").asList { NovelComment.fromJson(it.asObject()) },
            total = o.opt("total").asLong(),
            scoreCount = o.opt("score_count").asLong(),
            hasMore = o.opt("has_more").asBoolean(),
            nextOffset = o.opt("next_offset").asInt(),
            context = o.opt("context").asString(),
        )
    }
}

/**
 * NovelCommentReply 是一条小说评论回复：书评条目内嵌预览
 * （detail_reply_list）、二级全量列表（NovelBookCommentReplies）与
 * 三级全量列表（NovelBookReplyReplies）共用同一形状，2026-12-25
 * 匿名实测。CreateTimestamp 是 Unix 秒，UI 据此做相对时间分档。
 * ReplyCount 是该条下挂的三级回复数（服务端字段 reply_cnt；三级
 * 条目恒 0——三级之间互回仍平铺在同一三级列表里，靠
 * ReplyToReplyID 指认被回的那条，服务端 level 恒为 2 不区分）。
 * ReplyToCommentID 二级时是父书评 id、三级时是锚定的二级 id；
 * ReplyToReplyID 为 "0"/空表示直接回锚点，非空是被回的具体回复
 * id（其作者名服务端不下发，调用方按 id 在同列表/锚点里查）。
 * SubReplies 是服务端随二级条目下发的三级预览（sub_reply，
 * 实测至多 10 条，顺序原样保留上游），全量走 NovelBookReplyReplies。
 */
data class NovelCommentReply(
    val id: String = "",
    val text: String = "",
    val diggCount: Long = 0L,
    val replyCount: Long = 0L,
    val createTimestamp: Long = 0L,
    val userId: String = "",
    val userName: String = "",
    val userAvatar: String = "",
    val level: Int = 0,
    val serviceId: Int = 0,
    val replyToCommentId: String = "",
    val replyToReplyId: String = "",
    val subReplies: List<NovelCommentReply> = emptyList(),
    /**
     * Images 是附图/表情包贴纸（条目顶层 image_data/image_url），
     * 纯贴纸回复 Text 为空、只有这一项。
     */
    val images: List<CommentImage> = emptyList(),
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("id", id)
        put("text", text)
        put("digg_count", diggCount)
        put("reply_count", replyCount)
        put("create_timestamp", createTimestamp)
        put("user_id", userId)
        put("user_name", userName)
        put("user_avatar", userAvatar)
        put("level", level)
        put("service_id", serviceId)
        put("reply_to_comment_id", replyToCommentId)
        put("reply_to_reply_id", replyToReplyId)
        put("sub_replies", JSONArray(subReplies.map { it.toJson() }))
        put("images", JSONArray(images.map { it.toJson() }))
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): NovelCommentReply = NovelCommentReply(
            id = o.opt("id").asString(),
            text = o.opt("text").asString(),
            diggCount = o.opt("digg_count").asLong(),
            replyCount = o.opt("reply_count").asLong(),
            createTimestamp = o.opt("create_timestamp").asLong(),
            userId = o.opt("user_id").asString(),
            userName = o.opt("user_name").asString(),
            userAvatar = o.opt("user_avatar").asString(),
            level = o.opt("level").asInt(),
            serviceId = o.opt("service_id").asInt(),
            replyToCommentId = o.opt("reply_to_comment_id").asString(),
            replyToReplyId = o.opt("reply_to_reply_id").asString(),
            subReplies = o.opt("sub_replies").asList { NovelCommentReply.fromJson(it.asObject()) },
            images = o.opt("images").asList { CommentImage.fromJson(it.asObject()) },
        )
    }
}

/**
 * NovelReplyPage 是二级/三级回复全量列表的一页。翻页把
 * NextOffset 填回 NovelCommentReplyOptions.Offset；HasMore 为假即
 * 到底。Total 是该层总数（二级=data.reply_count，三级=
 * data.count），与父条目 ReplyCount 同口径。Items 顺序原样
 * 保留上游（二级热度序分页、三级服务端时间正序分页），解析层
 * 不重排；跨页拼全量按返回先后拼接、只按 id 去重保留首次
 * 位置。注意逐页反转≠全局倒序：每页单独反转再拼接会在页
 * 边界形成分块倒挂；全局反转上游序也不等于时间正序（热度
 * 混排），两者都不做。
 */
data class NovelReplyPage(
    val items: List<NovelCommentReply> = emptyList(),
    val total: Long = 0L,
    val hasMore: Boolean = false,
    val nextOffset: Int = 0,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("items", JSONArray(items.map { it.toJson() }))
        put("total", total)
        put("has_more", hasMore)
        put("next_offset", nextOffset)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): NovelReplyPage = NovelReplyPage(
            items = o.opt("items").asList { NovelCommentReply.fromJson(it.asObject()) },
            total = o.opt("total").asLong(),
            hasMore = o.opt("has_more").asBoolean(),
            nextOffset = o.opt("next_offset").asInt(),
        )
    }
}

/** NovelStatus 是客户端的 NovelCreationStatus；未给出时为 -1。 */
@JvmInline
value class NovelStatus(val value: Int) {
    companion object {
        /** 已完结 */
        val FINISHED = NovelStatus(0)
        /** 连载中 */
        val ONGOING = NovelStatus(1)
        /** 今日更新 */
        val UPDATED_TODAY = NovelStatus(3)
    }
}

/** PayType 是 pay_info.pay_type，取自 com.dragon.read.rpc.model.VideoPayType。 */
@JvmInline
value class PayType(val value: Int) {
    companion object {
        /** PayFree 表示无需账号即可观看。 */
        val FREE = PayType(0)
        /** PayVip 表示需要订阅。 */
        val VIP = PayType(1)
        /** PaySingle 表示需要单次购买。 */
        val SINGLE = PayType(2)
    }
}

/** Person 是演员或角色的主页。 */
data class Person(
    val userId: String = "",
    val name: String = "",
    val description: String = "",
    val avatarUrl: String = "",
    /**
     * Tags 是主页上的头衔（"女演员"、"虚拟人物"）；
     * Labels 是名字下方的小徽标（"水瓶座"）。
     */
    val tags: List<String> = emptyList(),
    val labels: List<String> = emptyList(),
    /** Followers 是粉丝数；Likes 是获赞数。 */
    val followers: Long = 0L,
    val likes: Long = 0L,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("user_id", userId)
        put("name", name)
        put("description", description)
        put("avatar_url", avatarUrl)
        put("tags", JSONArray(tags))
        put("labels", JSONArray(labels))
        put("followers", followers)
        put("likes", likes)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): Person = Person(
            userId = o.opt("user_id").asString(),
            name = o.opt("name").asString(),
            description = o.opt("description").asString(),
            avatarUrl = o.opt("avatar_url").asString(),
            tags = o.opt("tags").asList { it.asString() },
            labels = o.opt("labels").asList { it.asString() },
            followers = o.opt("followers").asLong(),
            likes = o.opt("likes").asLong(),
        )
    }
}

/**
 * PlatformType 是 video_platform，
 * 取自 com.dragon.read.rpc.model.VideoPlatformType。
 */
@JvmInline
value class PlatformType(val value: Int) {
    companion object {
        /** 未知；有声书带此值 */
        val UNKNOWN = PlatformType(0)
        /** 抖音 */
        val DOUYIN = PlatformType(1)
        /** UGC 视频 */
        val UGC_VIDEO = PlatformType(2)
        /** 站外与自制短剧 */
        val OUTER = PlatformType(3)
        /** 西瓜视频，电影来自这里 */
        val XIGUA = PlatformType(4)
        /** Chameleon */
        val CHAMELEON = PlatformType(5)
        /** 混合来源 */
        val MIXED = PlatformType(1024)
    }
}

/**
 * Playback 是一个已解析的匿名媒体模型。它描述服务端提供的内容，
 * 从不携带解密密钥或许可证材料。
 */
data class Playback(
    val episodeId: String = "",
    /** VideoID 是分集背后的媒体 id。 */
    val videoId: String = "",
    /** MediaType 是服务端的媒体类型，例如 "video"。 */
    val mediaType: String = "",
    val durationSeconds: Int = 0,
    /** ExpiresAt 是流 URL 失效的时间，单位是 unix 秒。 */
    val expiresAt: Long = 0L,
    /** Protected 标记加密的分集；参见 Stream.Protected。 */
    val protected: Boolean = false,
    val streams: List<Stream> = emptyList(),
    /**
     * AudioURL 是分段（DASH）作品（如长片电影）的独立音轨。
     * 单文件的表示形式留空。
     */
    val audioUrl: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("episode_id", episodeId)
        put("video_id", videoId)
        put("media_type", mediaType)
        put("duration_seconds", durationSeconds)
        put("expires_at", expiresAt)
        put("protected", protected)
        put("streams", JSONArray(streams.map { it.toJson() }))
        put("audio_url", audioUrl)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): Playback = Playback(
            episodeId = o.opt("episode_id").asString(),
            videoId = o.opt("video_id").asString(),
            mediaType = o.opt("media_type").asString(),
            durationSeconds = o.opt("duration_seconds").asInt(),
            expiresAt = o.opt("expires_at").asLong(),
            protected = o.opt("protected").asBoolean(),
            streams = o.opt("streams").asList { Stream.fromJson(it.asObject()) },
            audioUrl = o.opt("audio_url").asString(),
        )
    }
}

/** RankBoard 是某个榜单内容下的一个榜（推荐榜、热播榜……）。 */
data class RankBoard(
    val id: String = "",
    val name: String = "",
    val selected: Boolean = false,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("id", id)
        put("name", name)
        put("selected", selected)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): RankBoard = RankBoard(
            id = o.opt("id").asString(),
            name = o.opt("name").asString(),
            selected = o.opt("selected").asBoolean(),
        )
    }
}

/** RankChange 是榜单行的变动（客户端中的 RankChangeType）。 */
data class RankChange(
    val kind: RankChangeKind = RankChangeKind(0),
    /** Places 是该行变动的位数；新上榜或不变的行为 0。 */
    val places: Int = 0,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("kind", kind.value)
        put("places", places)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): RankChange = RankChange(
            kind = RankChangeKind(o.opt("kind").asInt()),
            places = o.opt("places").asInt(),
        )
    }
}

/** RankChangeKind 的取值即客户端的 RankChangeType。 */
@JvmInline
value class RankChangeKind(val value: Int) {
    companion object {
        /** 新上榜 */
        val NEW = RankChangeKind(0)
        /** 上升 RankChange.Places 位 */
        val UP = RankChangeKind(1)
        /** 下降 RankChange.Places 位 */
        val DOWN = RankChangeKind(2)
        /** 名次不变 */
        val UNCHANGED = RankChangeKind(3)
    }
}

/**
 * RankContent 是短剧榜单页的一个内容
 * （全部、真人剧、漫剧、AI剧、系列剧、演员），带有自己的各个榜。
 */
data class RankContent(
    val id: String = "",
    val name: String = "",
    val selected: Boolean = false,
    val boards: List<RankBoard> = emptyList(),
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("id", id)
        put("name", name)
        put("selected", selected)
        put("boards", JSONArray(boards.map { it.toJson() }))
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): RankContent = RankContent(
            id = o.opt("id").asString(),
            name = o.opt("name").asString(),
            selected = o.opt("selected").asBoolean(),
            boards = o.opt("boards").asList { RankBoard.fromJson(it.asObject()) },
        )
    }
}

/** RankItem 是榜单的一行。 */
data class RankItem(
    /** Rank 是服务端给该行的名次（参见 Position）。 */
    val rank: Int = 0,
    /** Votes 和 Kind 用于活动榜单行：分别是票数和服务端的条目类型，原样透传。 */
    val votes: Long = 0L,
    val kind: Int = 0,
    /** Actor 在书籍榜单上是作者，在活动榜单或短剧演员榜上是演员名。 */
    val actor: String = "",
    val seriesId: String = "",
    val title: String = "",
    val coverUrl: String = "",
    /** Score 是显示的热度（"2550万热度"、"998万推荐"、"平台推荐"）。 */
    val score: String = "",
    /** EpisodeCount 由短剧榜单填充。 */
    val episodeCount: Int = 0,
    /**
     * Position 是该行在短剧榜单页上的名次，从 1 开始。Rank 是服务端自己的编号，
     * 在推广行前后会重复，在推荐榜上是个性化的。
     */
    val position: Int = 0,
    /**
     * Promoted 标记服务端插入短剧榜单的行：它显示 "平台推荐" 而非热度，
     * 名次照抄下一行（实测）。
     */
    val promoted: Boolean = false,
    /**
     * ActorID、AvatarURL、Intro 和 Details 用于短剧榜单的演员行，
     * 该行的 Actor 是名字，Score 是人气。Intro 列出作品；
     * Details 存放 "67部作品" 这样的行。
     */
    val actorId: String = "",
    /** UserID 是演员的账号，即 ActorProfile 和 ActorWorks 接受的 id。 */
    val userId: String = "",
    val avatarUrl: String = "",
    val intro: String = "",
    val details: List<String> = emptyList(),
    /** Change 是该行相对上一期榜单的变动（如果有）。 */
    val change: RankChange? = null,
    /** Description 是简介（video_desc），短剧榜单行可用时填充。 */
    val description: String = "",
    /** Rating 是评分原文（如 "8.4"），来自 video_data.score。 */
    val rating: String = "",
    /** HeatText 是热度文案（如 "4386万热度"），来自 secondary_info_list。 */
    val heatText: String = "",
    /** Category 是主分类名（如 "剧情"），来自 sub_title_list 中 data_type=3 的项。 */
    val category: String = "",
    /** Actors 是主演名（sub_title_list 中 data_type=23 的项，多个以 " / " 连接）。 */
    val actors: String = "",
    /** TagText 是角标文案（如 "新剧"），来自 tag_info.text。 */
    val tagText: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("rank", rank)
        put("votes", votes)
        put("kind", kind)
        put("actor", actor)
        put("series_id", seriesId)
        put("title", title)
        put("cover_url", coverUrl)
        put("score", score)
        put("episode_count", episodeCount)
        put("position", position)
        put("promoted", promoted)
        put("actor_id", actorId)
        put("user_id", userId)
        put("avatar_url", avatarUrl)
        put("intro", intro)
        put("details", JSONArray(details))
        put("change", change?.toJson())
        put("description", description)
        put("rating", rating)
        put("heat_text", heatText)
        put("category", category)
        put("actors", actors)
        put("tag_text", tagText)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): RankItem = RankItem(
            rank = o.opt("rank").asInt(),
            votes = o.opt("votes").asLong(),
            kind = o.opt("kind").asInt(),
            actor = o.opt("actor").asString(),
            seriesId = o.opt("series_id").asString(),
            title = o.opt("title").asString(),
            coverUrl = o.opt("cover_url").asString(),
            score = o.opt("score").asString(),
            episodeCount = o.opt("episode_count").asInt(),
            position = o.opt("position").asInt(),
            promoted = o.opt("promoted").asBoolean(),
            actorId = o.opt("actor_id").asString(),
            userId = o.opt("user_id").asString(),
            avatarUrl = o.opt("avatar_url").asString(),
            intro = o.opt("intro").asString(),
            details = o.opt("details").asList { it.asString() },
            change = (o.opt("change") as? JSONObject)?.let(RankChange::fromJson),
            description = o.opt("description").asString(),
            rating = o.opt("rating").asString(),
            heatText = o.opt("heat_text").asString(),
            category = o.opt("category").asString(),
            actors = o.opt("actors").asString(),
            tagText = o.opt("tag_text").asString(),
        )
    }
}

/** RankList 是活动的一个榜单频道。 */
data class RankList(
    val id: String = "",
    val name: String = "",
    /** Type 和 Size 是服务端的榜单类型和长度，原样透传。 */
    val type: Int = 0,
    val size: Int = 0,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("id", id)
        put("name", name)
        put("type", type)
        put("size", size)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): RankList = RankList(
            id = o.opt("id").asString(),
            name = o.opt("name").asString(),
            type = o.opt("type").asInt(),
            size = o.opt("size").asInt(),
        )
    }
}

/** Ranking 是一个活动榜单页。 */
data class Ranking(
    val listName: String = "",
    /** Lists 是该活动的其他榜单频道。 */
    val lists: List<RankList> = emptyList(),
    val items: List<RankItem> = emptyList(),
    val hasMore: Boolean = false,
    /**
     * NextOffset 用于续取列表（RankRows 把它当作 offset）；
     * SessionID 是服务端上报的分页会话。
     */
    val nextOffset: Int = 0,
    /** ActivityStage 和 CanVote 是服务端上报的活动状态。 */
    val activityStage: Int = 0,
    val canVote: Boolean = false,
    val sessionId: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("list_name", listName)
        put("lists", JSONArray(lists.map { it.toJson() }))
        put("items", JSONArray(items.map { it.toJson() }))
        put("has_more", hasMore)
        put("next_offset", nextOffset)
        put("activity_stage", activityStage)
        put("can_vote", canVote)
        put("session_id", sessionId)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): Ranking = Ranking(
            listName = o.opt("list_name").asString(),
            lists = o.opt("lists").asList { RankList.fromJson(it.asObject()) },
            items = o.opt("items").asList { RankItem.fromJson(it.asObject()) },
            hasMore = o.opt("has_more").asBoolean(),
            nextOffset = o.opt("next_offset").asInt(),
            activityStage = o.opt("activity_stage").asInt(),
            canVote = o.opt("can_vote").asBoolean(),
            sessionId = o.opt("session_id").asString(),
        )
    }
}

/**
 * Recommend 是一部短剧的相关视频单元：包含各行、单元标题，
 * 以及客户端为后续请求保留的分页会话。
 */
data class Recommend(
    val cellTitle: String = "",
    val sessionId: String = "",
    val items: List<SeriesSummary> = emptyList(),
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("cell_title", cellTitle)
        put("session_id", sessionId)
        put("items", JSONArray(items.map { it.toJson() }))
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): Recommend = Recommend(
            cellTitle = o.opt("cell_title").asString(),
            sessionId = o.opt("session_id").asString(),
            items = o.opt("items").asList { SeriesSummary.fromJson(it.asObject()) },
        )
    }
}

/**
 * RelatedVideo 是小说关联的一部改编短剧（related_video 的
 * related_video_version_list 一条）：VideoVersionID 是短剧侧的
 * series_id，可直接进短剧详情；SubTitle 是副标题行（如集数/
 * 播放量文案），服务端给出时才有。
 */
data class RelatedVideo(
    val videoVersionId: String = "",
    val title: String = "",
    val cover: String = "",
    val subTitle: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("video_version_id", videoVersionId)
        put("title", title)
        put("cover", cover)
        put("sub_title", subTitle)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): RelatedVideo = RelatedVideo(
            videoVersionId = o.opt("video_version_id").asString(),
            title = o.opt("title").asString(),
            cover = o.opt("cover").asString(),
            subTitle = o.opt("sub_title").asString(),
        )
    }
}

/**
 * RelatedWork 是 plan 接口 show_type=547 格里的一部相关作品：
 * SeriesID 可直接进短剧详情；TagText 是服务端原样下发的角标
 * 文案（tag_info.text：家族季为「第N季」，跨改编为「同IP」）；
 * Upcoming 为真表示预约壳——集数为 0（episode_cnt=0，如废土
 * 第四季），此时副标题不写「共0集」，改写「即将上线」。
 */
data class RelatedWork(
    val seriesId: String = "",
    val title: String = "",
    val cover: String = "",
    val episodeCount: Int = 0,
    val score: String = "",
    val seasonIndex: Int = 0,
    val tagText: String = "",
    val vertical: Boolean = false,
    val upcoming: Boolean = false,
    /**
     * SeasonCount 是同 IP 该部剧相关行显示的季数：已上线季的
     * 行数，取系列剧行（Seasons，与详情页选季同一份数据）逐行
     * 判已上线后得出，待上线/预约季不计（用户 2026-12-08 定）；
     * 季表缺号也按实际行数算（如聚宝仙盆无 S7 行、已上线
     * 15 行，显示 15）。不是本次 plan 返回里数出来的条数——
     * plan 每次只抽一部分季回来。全未上线时为 0，调用方据此
     * 不显示季数。
     */
    val seasonCount: Int = 0,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("series_id", seriesId)
        put("title", title)
        put("cover", cover)
        put("episode_count", episodeCount)
        put("score", score)
        put("season_index", seasonIndex)
        put("tag_text", tagText)
        put("vertical", vertical)
        put("upcoming", upcoming)
        put("season_count", seasonCount)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): RelatedWork = RelatedWork(
            seriesId = o.opt("series_id").asString(),
            title = o.opt("title").asString(),
            cover = o.opt("cover").asString(),
            episodeCount = o.opt("episode_count").asInt(),
            score = o.opt("score").asString(),
            seasonIndex = o.opt("season_index").asInt(),
            tagText = o.opt("tag_text").asString(),
            vertical = o.opt("vertical").asBoolean(),
            upcoming = o.opt("upcoming").asBoolean(),
            seasonCount = o.opt("season_count").asInt(),
        )
    }
}

/** ReviewAiItem 是 AI 剧评总结的一个维度（extra.ai_summary.items）。 */
data class ReviewAiItem(
    val dimension: String = "",
    val text: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("dimension", dimension)
        put("text", text)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): ReviewAiItem = ReviewAiItem(
            dimension = o.opt("dimension").asString(),
            text = o.opt("text").asString(),
        )
    }
}

/**
 * ReviewFilterTag 是剧评页顶部的筛选标签（extra.filter_tag）：
 * 点选后以 TagID 重新请求列表（business_param.tag_id）。
 */
data class ReviewFilterTag(
    val id: String = "",
    val name: String = "",
    val count: Long = 0L,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("id", id)
        put("name", name)
        put("count", count)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): ReviewFilterTag = ReviewFilterTag(
            id = o.opt("id").asString(),
            name = o.opt("name").asString(),
            count = o.opt("count").asLong(),
        )
    }
}

/** Season 是合集（多季合集）中的一项。 */
data class Season(
    val seriesId: String = "",
    val title: String = "",
    /** Index 是季序号，从 1 开始。 */
    val index: Int = 0,
    val coverUrl: String = "",
    val episodeCount: Int = 0,
    val status: SeriesStatus = SeriesStatus(0),
    /**
     * OnlineText 是平台给未上线季的上线文案（如 "预计12月19日上线"），
     * 来自系列行 sub_title_list；已上线季为空。
     */
    val onlineText: String = "",
    /** ReserveText 是未上线季的预约文案（如 "12.2万人预约"）。 */
    val reserveText: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("series_id", seriesId)
        put("title", title)
        put("index", index)
        put("cover_url", coverUrl)
        put("episode_count", episodeCount)
        put("status", status.value)
        put("online_text", onlineText)
        put("reserve_text", reserveText)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): Season = Season(
            seriesId = o.opt("series_id").asString(),
            title = o.opt("title").asString(),
            index = o.opt("index").asInt(),
            coverUrl = o.opt("cover_url").asString(),
            episodeCount = o.opt("episode_count").asInt(),
            status = SeriesStatus(o.opt("status").asInt()),
            onlineText = o.opt("online_text").asString(),
            reserveText = o.opt("reserve_text").asString(),
        )
    }
}

/** Series 是一部短剧的详情视图。 */
data class Series(
    val id: String = "",
    val title: String = "",
    val description: String = "",
    val coverUrl: String = "",
    /**
     * CoverExpiresAt 是 CoverURL 的签名过期时间（x-expires）；
     * 过期后要从 API 重新获取封面。
     */
    val coverExpiresAt: String = "",
    val episodeCount: Int = 0,
    /** Author、Category 和 Words 由分类页的行填充。 */
    val author: String = "",
    val category: String = "",
    val words: Long = 0L,
    /** HeatText 是服务端给的热度文案（如 "5418万热度"），来自推荐理由/次要信息行。 */
    val heatText: String = "",
    /** Rating 是评分原文（如 "8.4"），只有部分列表面（搜索/榜单）提供。 */
    val rating: String = "",
    /** Tags 是分类名以 "·" 连接的标签串（如 "剧情·重生·逆袭"）。 */
    val tags: String = "",
    /**
     * PlayCount 是播放量（series_play_cnt / play_cnt），可用时填充。
     * JSON 名用 list_play_count，避免与 Series.PlayCount（play_count）冲突。
     */
    val listPlayCount: Long = 0L,
    /**
     * PlatformCode 是 video_platform（0=书籍/有声书，其余为视频平台），列表面可用时填充。
     * JSON 名用 platform_code，避免与 Series.Platform（同名 platform）冲突。
     */
    val platformCode: Int = 0,
    /**
     * TotalPrice 是书籍的整本币价（total_price），>0 表示该书参与金币付费；
     * 0 表示免费。只在书籍列表面（分类落地页）填充。
     */
    val totalPrice: Long = 0L,
    /**
     * AudioBookIDs 是该小说关联的真人有声书 book_id 列表
     * （related_audio_bookids），只在书籍列表面填充。
     */
    val audioBookIds: List<String> = emptyList(),
    /** Status 是发布状态；PayType 是付费墙状态。 */
    val status: SeriesStatus = SeriesStatus(0),
    val payType: PayType = PayType(0),
    /** ContentType 和 Platform 描述作品是什么、来自哪里（短剧、电影、漫剧……）。 */
    val contentType: ContentType = ContentType(0),
    val platform: PlatformType = PlatformType(0),
    /** Heat 是原始热度分；App 将其显示为 "红果热度值N万"。 */
    val heat: Long = 0L,
    /** PlayCount 是短剧的总播放量（series_play_cnt）。 */
    val playCount: Long = 0L,
    /** FollowCount 和 DiggCount 是标题旁显示的计数。 */
    val followCount: Long = 0L,
    val diggCount: Long = 0L,
    /** CreatedAt 是发布时间（create_time，unix 秒）。 */
    val createdAt: String = "",
    /** RightText 是集数旁的角标（"更新至12集"）。 */
    val rightText: String = "",
    /** Subtitles 是标题下方的简短状态行。 */
    val subtitles: List<String> = emptyList(),
    /** AgeGate 对不受限的作品为 0。 */
    val ageGate: Int = 0,
    /** IsMultiSeason 标记属于多季合集的作品。 */
    val isMultiSeason: Boolean = false,
    /** SeasonIndex 是该合集内的季序号，从 1 开始。 */
    val seasonIndex: Int = 0,
    /** RelatedAlbumID 是各季共用的合集 id。 */
    val relatedAlbumId: String = "",
    /** RelatedNovelBookID 是短剧改编的小说（如已公开）。 */
    val relatedNovelBookId: String = "",
    /** Novel 是详情页链接的原著小说（video_relate_book），服务端给出时才有。 */
    val novel: Novel? = null,
    /** Rows 是详情页的次要信息行（季、分类、演员）。 */
    val rows: List<InfoRow> = emptyList(),
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("id", id)
        put("title", title)
        put("description", description)
        put("cover_url", coverUrl)
        put("cover_expires_at", coverExpiresAt)
        put("episode_count", episodeCount)
        put("author", author)
        put("category", category)
        put("words", words)
        put("heat_text", heatText)
        put("rating", rating)
        put("tags", tags)
        put("list_play_count", listPlayCount)
        put("platform_code", platformCode)
        put("total_price", totalPrice)
        put("audio_book_ids", JSONArray(audioBookIds))
        put("status", status.value)
        put("pay_type", payType.value)
        put("content_type", contentType.value)
        put("platform", platform.value)
        put("heat", heat)
        put("play_count", playCount)
        put("follow_count", followCount)
        put("digg_count", diggCount)
        put("created_at", createdAt)
        put("right_text", rightText)
        put("subtitles", JSONArray(subtitles))
        put("age_gate", ageGate)
        put("is_multi_season", isMultiSeason)
        put("season_index", seasonIndex)
        put("related_album_id", relatedAlbumId)
        put("related_novel_book_id", relatedNovelBookId)
        put("novel", novel?.toJson())
        put("rows", JSONArray(rows.map { it.toJson() }))
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): Series = Series(
            id = o.opt("id").asString(),
            title = o.opt("title").asString(),
            description = o.opt("description").asString(),
            coverUrl = o.opt("cover_url").asString(),
            coverExpiresAt = o.opt("cover_expires_at").asString(),
            episodeCount = o.opt("episode_count").asInt(),
            author = o.opt("author").asString(),
            category = o.opt("category").asString(),
            words = o.opt("words").asLong(),
            heatText = o.opt("heat_text").asString(),
            rating = o.opt("rating").asString(),
            tags = o.opt("tags").asString(),
            listPlayCount = o.opt("list_play_count").asLong(),
            platformCode = o.opt("platform_code").asInt(),
            totalPrice = o.opt("total_price").asLong(),
            audioBookIds = o.opt("audio_book_ids").asList { it.asString() },
            status = SeriesStatus(o.opt("status").asInt()),
            payType = PayType(o.opt("pay_type").asInt()),
            contentType = ContentType(o.opt("content_type").asInt()),
            platform = PlatformType(o.opt("platform").asInt()),
            heat = o.opt("heat").asLong(),
            playCount = o.opt("play_count").asLong(),
            followCount = o.opt("follow_count").asLong(),
            diggCount = o.opt("digg_count").asLong(),
            createdAt = o.opt("created_at").asString(),
            rightText = o.opt("right_text").asString(),
            subtitles = o.opt("subtitles").asList { it.asString() },
            ageGate = o.opt("age_gate").asInt(),
            isMultiSeason = o.opt("is_multi_season").asBoolean(),
            seasonIndex = o.opt("season_index").asInt(),
            relatedAlbumId = o.opt("related_album_id").asString(),
            relatedNovelBookId = o.opt("related_novel_book_id").asString(),
            novel = (o.opt("novel") as? JSONObject)?.let(Novel::fromJson),
            rows = o.opt("rows").asList { InfoRow.fromJson(it.asObject()) },
        )
    }
}

/** SeriesDetail 是一部短剧及其分集，由批量读取返回。 */
data class SeriesDetail(
    val series: Series? = null,
    val episodes: List<Episode> = emptyList(),
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("series", series?.toJson())
        put("episodes", JSONArray(episodes.map { it.toJson() }))
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): SeriesDetail = SeriesDetail(
            series = (o.opt("series") as? JSONObject)?.let(Series::fromJson),
            episodes = o.opt("episodes").asList { Episode.fromJson(it.asObject()) },
        )
    }
}

/**
 * SeriesReviewItem 是一条剧评（整部剧维度的带分评论，与分集评论面板是
 * 两条流，见 Client.SeriesReviews）。在面板条目字段之外多带：评分
 * （10 分制，服务端 expand.score）、评分后文案（expand.score_suffix_text，
 * 如「观看39分钟后点评」，服务端原文）、作者身份徽章（user_tag 的
 * user_title_info，如「出品方」，含官方给的文字/底色）与 VIP 图标。
 */
data class SeriesReviewItem(
    val id: String = "",
    val text: String = "",
    val userId: String = "",
    val nickname: String = "",
    val avatar: String = "",
    val diggCount: Long = 0L,
    val replyCount: Long = 0L,
    val createTimestamp: Long = 0L,
    val offsetMs: Long = 0L,
    val replyToCommentId: String = "",
    val replyToReplyId: String = "",
    val replyToUserId: String = "",
    val replyToNickname: String = "",
    /**
     * Images 是附图/表情包贴纸（common.content.image_data_list），
     * 纯贴纸评论 Text 为空、只有这一项。
     */
    val images: List<CommentImage> = emptyList(),
    val score: Double = 0.0,
    val scoreSuffix: String = "",
    val userTitle: String = "",
    val userTitleColor: String = "",
    val userTitleBg: String = "",
    val vipIcon: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("id", id)
        put("text", text)
        put("user_id", userId)
        put("nickname", nickname)
        put("avatar", avatar)
        put("digg_count", diggCount)
        put("reply_count", replyCount)
        put("create_timestamp", createTimestamp)
        put("offset_ms", offsetMs)
        put("reply_to_comment_id", replyToCommentId)
        put("reply_to_reply_id", replyToReplyId)
        put("reply_to_user_id", replyToUserId)
        put("reply_to_nickname", replyToNickname)
        put("images", JSONArray(images.map { it.toJson() }))
        put("score", score)
        put("score_suffix", scoreSuffix)
        put("user_title", userTitle)
        put("user_title_color", userTitleColor)
        put("user_title_bg", userTitleBg)
        put("vip_icon", vipIcon)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): SeriesReviewItem = SeriesReviewItem(
            id = o.opt("id").asString(),
            text = o.opt("text").asString(),
            userId = o.opt("user_id").asString(),
            nickname = o.opt("nickname").asString(),
            avatar = o.opt("avatar").asString(),
            diggCount = o.opt("digg_count").asLong(),
            replyCount = o.opt("reply_count").asLong(),
            createTimestamp = o.opt("create_timestamp").asLong(),
            offsetMs = o.opt("offset_ms").asLong(),
            replyToCommentId = o.opt("reply_to_comment_id").asString(),
            replyToReplyId = o.opt("reply_to_reply_id").asString(),
            replyToUserId = o.opt("reply_to_user_id").asString(),
            replyToNickname = o.opt("reply_to_nickname").asString(),
            images = o.opt("images").asList { CommentImage.fromJson(it.asObject()) },
            score = o.opt("score").asDouble(),
            scoreSuffix = o.opt("score_suffix").asString(),
            userTitle = o.opt("user_title").asString(),
            userTitleColor = o.opt("user_title_color").asString(),
            userTitleBg = o.opt("user_title_bg").asString(),
            vipIcon = o.opt("vip_icon").asString(),
        )
    }
}

/**
 * SeriesReviewPage 是剧评流的一页。除评论条目与翻页游标外，首页还带
 * extra 区的整页数据：AI 总结（AiSummary 为总述，AiItems 为分维度）、
 * 筛选标签、可信分与打分人数、收藏数。翻页（带 cursor 的后续页）
 * 时这些字段服务端未必再给，调用方应保留首页的值。
 */
data class SeriesReviewPage(
    val items: List<SeriesReviewItem> = emptyList(),
    val cursor: String = "",
    val hasMore: Boolean = false,
    val total: Int = 0,
    val aiSummary: String = "",
    val aiItems: List<ReviewAiItem> = emptyList(),
    val filterTags: List<ReviewFilterTag> = emptyList(),
    val credibilityScore: Double = 0.0,
    val credibilityCount: Long = 0L,
    val collectorsCount: Long = 0L,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("items", JSONArray(items.map { it.toJson() }))
        put("cursor", cursor)
        put("has_more", hasMore)
        put("total", total)
        put("ai_summary", aiSummary)
        put("ai_items", JSONArray(aiItems.map { it.toJson() }))
        put("filter_tags", JSONArray(filterTags.map { it.toJson() }))
        put("credibility_score", credibilityScore)
        put("credibility_count", credibilityCount)
        put("collectors_count", collectorsCount)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): SeriesReviewPage = SeriesReviewPage(
            items = o.opt("items").asList { SeriesReviewItem.fromJson(it.asObject()) },
            cursor = o.opt("cursor").asString(),
            hasMore = o.opt("has_more").asBoolean(),
            total = o.opt("total").asInt(),
            aiSummary = o.opt("ai_summary").asString(),
            aiItems = o.opt("ai_items").asList { ReviewAiItem.fromJson(it.asObject()) },
            filterTags = o.opt("filter_tags").asList { ReviewFilterTag.fromJson(it.asObject()) },
            credibilityScore = o.opt("credibility_score").asDouble(),
            credibilityCount = o.opt("credibility_count").asLong(),
            collectorsCount = o.opt("collectors_count").asLong(),
        )
    }
}

/**
 * SeriesReviewSummary 是详情页剧评入口行要的摘要（旧版 book 剧评
 * 接口）：平台原文的人点评文案（如「114人点评」）、打分人数、评论数，
 * 以及首条剧评的评分与正文预览。整页数据走 SeriesReviews。
 */
data class SeriesReviewSummary(
    val context: String = "",
    val scoreCount: Long = 0L,
    val commentCount: Long = 0L,
    val firstScore: Double = 0.0,
    val firstText: String = "",
    val hasFirst: Boolean = false,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("context", context)
        put("score_count", scoreCount)
        put("comment_count", commentCount)
        put("first_score", firstScore)
        put("first_text", firstText)
        put("has_first", hasFirst)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): SeriesReviewSummary = SeriesReviewSummary(
            context = o.opt("context").asString(),
            scoreCount = o.opt("score_count").asLong(),
            commentCount = o.opt("comment_count").asLong(),
            firstScore = o.opt("first_score").asDouble(),
            firstText = o.opt("first_text").asString(),
            hasFirst = o.opt("has_first").asBoolean(),
        )
    }
}

/**
 * SeriesStatus 是短剧的发布状态，由 data.video_data.series_status 携带。
 *
 * 名称取自官方 App 的枚举 com.dragon.read.rpc.model.SeriesStatus（
 * SeriesUpdating、SeriesEnd、SeriesUpdateTaday、SeriesUpdateStop）；
 * 值 0 和 1 也已在线上实测。
 */
@JvmInline
value class SeriesStatus(val value: Int) {
    companion object {
        /** SeriesUpdating 是未完结的短剧（"更新至 N 集"）。 */
        val UPDATING = SeriesStatus(0)
        /** SeriesEnd 是已完结的短剧（"全 N 集"）。 */
        val END = SeriesStatus(1)
        /** SeriesUpdatedToday 是枚举中的“今日更新”状态（推断）。 */
        val UPDATED_TODAY = SeriesStatus(3)
        /** SeriesUpdateStopped 是枚举中的“停止更新”状态（推断）。 */
        val UPDATE_STOPPED = SeriesStatus(4)
    }
}

/** SeriesSummary 是公开目录中的一行。ID 和标题是稳定字段。 */
data class SeriesSummary(
    val id: String = "",
    val title: String = "",
    val description: String = "",
    val coverUrl: String = "",
    /**
     * CoverExpiresAt 是 CoverURL 的签名过期时间（x-expires）；
     * 过期后要从 API 重新获取封面。
     */
    val coverExpiresAt: String = "",
    val episodeCount: Int = 0,
    /** Author、Category 和 Words 由分类页的行填充。 */
    val author: String = "",
    val category: String = "",
    val words: Long = 0L,
    /** HeatText 是服务端给的热度文案（如 "5418万热度"），来自推荐理由/次要信息行。 */
    val heatText: String = "",
    /** Rating 是评分原文（如 "8.4"），只有部分列表面（搜索/榜单）提供。 */
    val rating: String = "",
    /** Tags 是分类名以 "·" 连接的标签串（如 "剧情·重生·逆袭"）。 */
    val tags: String = "",
    /**
     * PlayCount 是播放量（series_play_cnt / play_cnt），可用时填充。
     * JSON 名用 list_play_count，避免与 Series.PlayCount（play_count）冲突。
     */
    val listPlayCount: Long = 0L,
    /**
     * PlatformCode 是 video_platform（0=书籍/有声书，其余为视频平台），列表面可用时填充。
     * JSON 名用 platform_code，避免与 Series.Platform（同名 platform）冲突。
     */
    val platformCode: Int = 0,
    /**
     * TotalPrice 是书籍的整本币价（total_price），>0 表示该书参与金币付费；
     * 0 表示免费。只在书籍列表面（分类落地页）填充。
     */
    val totalPrice: Long = 0L,
    /**
     * AudioBookIDs 是该小说关联的真人有声书 book_id 列表
     * （related_audio_bookids），只在书籍列表面填充。
     */
    val audioBookIds: List<String> = emptyList(),
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("id", id)
        put("title", title)
        put("description", description)
        put("cover_url", coverUrl)
        put("cover_expires_at", coverExpiresAt)
        put("episode_count", episodeCount)
        put("author", author)
        put("category", category)
        put("words", words)
        put("heat_text", heatText)
        put("rating", rating)
        put("tags", tags)
        put("list_play_count", listPlayCount)
        put("platform_code", platformCode)
        put("total_price", totalPrice)
        put("audio_book_ids", JSONArray(audioBookIds))
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): SeriesSummary = SeriesSummary(
            id = o.opt("id").asString(),
            title = o.opt("title").asString(),
            description = o.opt("description").asString(),
            coverUrl = o.opt("cover_url").asString(),
            coverExpiresAt = o.opt("cover_expires_at").asString(),
            episodeCount = o.opt("episode_count").asInt(),
            author = o.opt("author").asString(),
            category = o.opt("category").asString(),
            words = o.opt("words").asLong(),
            heatText = o.opt("heat_text").asString(),
            rating = o.opt("rating").asString(),
            tags = o.opt("tags").asString(),
            listPlayCount = o.opt("list_play_count").asLong(),
            platformCode = o.opt("platform_code").asInt(),
            totalPrice = o.opt("total_price").asLong(),
            audioBookIds = o.opt("audio_book_ids").asList { it.asString() },
        )
    }
}

/**
 * ShareInfo 是官方分享面板点开时服务端现生成的分享载荷
 * （GET /reading/user/share/info/v1/，见 sdk.ShareInfo）。
 * 字段原样透传上游 ShareInfo/ShareBookInfo，调用方按官方
 * 组装口径拼 title/desc/link/image，不要自己造短链：
 *   - 小说 title = Text 非空取 Text，否则「推荐一本好书《BookName》」；
 *     desc = SubText 非空取 SubText，否则 BookAbstract；
 *     image = ThumbURL；link = ShareURL（ShortURL 为短链形态）。
 *   - 短剧 title = BookTitleFmt 以剧名格式化（如「跟我一起免费看
 *     《%s》」），缺失时同式兜底；desc = SubText 或 BookAbstract；
 *     image = ThumbURL；link = ShareURL。
 *
 * ClipboardText 是官方「复制链接」整段文案（含口令/短链），
 * CopyLinkText 是复制链接标题文案。Schema 是唤起官方 App 的
 * dragon8662:// 深链，第三方分享不要用它当 link（微信打不开）。
 * DetailOptShareURL、PosterWithQRCodeText、PosterNoQRCodeText、
 * WeiboShareText、ScreenshotURL 是官方详情/海报/微博/截图分享
 * 字段，原样透传，上游未下发时为空。
 */
data class ShareInfo(
    val text: String = "",
    val subText: String = "",
    val shareUrl: String = "",
    val shortUrl: String = "",
    val detailOptShareUrl: String = "",
    val schema: String = "",
    val clipboardText: String = "",
    val copyLinkText: String = "",
    val coverUrl: String = "",
    val posterCoverUrl: String = "",
    val videoCoverUrl: String = "",
    val screenshotUrl: String = "",
    val posterWithQrcodeText: String = "",
    val posterNoQrcodeText: String = "",
    val weiboShareText: String = "",
    val uniqueShareId: String = "",
    val hasLandingPage: Boolean = false,
    val status: Int = 0,
    val bookId: String = "",
    val bookName: String = "",
    val bookTitleFmt: String = "",
    val bookAbstract: String = "",
    val thumbUrl: String = "",
    val author: String = "",
    val category: String = "",
    val tags: String = "",
    val serialCount: Int = 0,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("text", text)
        put("sub_text", subText)
        put("share_url", shareUrl)
        put("short_url", shortUrl)
        put("detail_opt_share_url", detailOptShareUrl)
        put("schema", schema)
        put("clipboard_text", clipboardText)
        put("copy_link_text", copyLinkText)
        put("cover_url", coverUrl)
        put("poster_cover_url", posterCoverUrl)
        put("video_cover_url", videoCoverUrl)
        put("screenshot_url", screenshotUrl)
        put("poster_with_qrcode_text", posterWithQrcodeText)
        put("poster_no_qrcode_text", posterNoQrcodeText)
        put("weibo_share_text", weiboShareText)
        put("unique_share_id", uniqueShareId)
        put("has_landing_page", hasLandingPage)
        put("status", status)
        put("book_id", bookId)
        put("book_name", bookName)
        put("book_title_fmt", bookTitleFmt)
        put("book_abstract", bookAbstract)
        put("thumb_url", thumbUrl)
        put("author", author)
        put("category", category)
        put("tags", tags)
        put("serial_count", serialCount)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): ShareInfo = ShareInfo(
            text = o.opt("text").asString(),
            subText = o.opt("sub_text").asString(),
            shareUrl = o.opt("share_url").asString(),
            shortUrl = o.opt("short_url").asString(),
            detailOptShareUrl = o.opt("detail_opt_share_url").asString(),
            schema = o.opt("schema").asString(),
            clipboardText = o.opt("clipboard_text").asString(),
            copyLinkText = o.opt("copy_link_text").asString(),
            coverUrl = o.opt("cover_url").asString(),
            posterCoverUrl = o.opt("poster_cover_url").asString(),
            videoCoverUrl = o.opt("video_cover_url").asString(),
            screenshotUrl = o.opt("screenshot_url").asString(),
            posterWithQrcodeText = o.opt("poster_with_qrcode_text").asString(),
            posterNoQrcodeText = o.opt("poster_no_qrcode_text").asString(),
            weiboShareText = o.opt("weibo_share_text").asString(),
            uniqueShareId = o.opt("unique_share_id").asString(),
            hasLandingPage = o.opt("has_landing_page").asBoolean(),
            status = o.opt("status").asInt(),
            bookId = o.opt("book_id").asString(),
            bookName = o.opt("book_name").asString(),
            bookTitleFmt = o.opt("book_title_fmt").asString(),
            bookAbstract = o.opt("book_abstract").asString(),
            thumbUrl = o.opt("thumb_url").asString(),
            author = o.opt("author").asString(),
            category = o.opt("category").asString(),
            tags = o.opt("tags").asString(),
            serialCount = o.opt("serial_count").asInt(),
        )
    }
}

/** ShortFilterPage 是符合筛选条件的短剧的一页。 */
data class ShortFilterPage(
    val items: List<SeriesSummary> = emptyList(),
    val hasMore: Boolean = false,
    /** Cursor 用于续取列表；它携带已展示的短剧，服务端会跳过它们。 */
    val cursor: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("items", JSONArray(items.map { it.toJson() }))
        put("has_more", hasMore)
        put("cursor", cursor)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): ShortFilterPage = ShortFilterPage(
            items = o.opt("items").asList { SeriesSummary.fromJson(it.asObject()) },
            hasMore = o.opt("has_more").asBoolean(),
            cursor = o.opt("cursor").asString(),
        )
    }
}

/** ShortRanking 是短剧榜单的一页。 */
data class ShortRanking(
    /** Contents 是该页的目录：每个内容及其各个榜。 */
    val contents: List<RankContent> = emptyList(),
    /** Content 和 Board 是本页对应的 ID。 */
    val content: String = "",
    val board: String = "",
    /** Version 是服务端上报的榜单版本。 */
    val version: String = "",
    val items: List<RankItem> = emptyList(),
    val hasMore: Boolean = false,
    val cursor: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("contents", JSONArray(contents.map { it.toJson() }))
        put("content", content)
        put("board", board)
        put("version", version)
        put("items", JSONArray(items.map { it.toJson() }))
        put("has_more", hasMore)
        put("cursor", cursor)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): ShortRanking = ShortRanking(
            contents = o.opt("contents").asList { RankContent.fromJson(it.asObject()) },
            content = o.opt("content").asString(),
            board = o.opt("board").asString(),
            version = o.opt("version").asString(),
            items = o.opt("items").asList { RankItem.fromJson(it.asObject()) },
            hasMore = o.opt("has_more").asBoolean(),
            cursor = o.opt("cursor").asString(),
        )
    }
}

/**
 * Stream 是媒体模型中的一个表示形式。Protected
 * 标记官方客户端在内部解密的表示形式；sdk.ContentKey 从模型的 KeyMaterial
 * 还原它的密钥。
 */
data class Stream(
    /**
     * Definition 是分辨率标签（"720p"）；Quality 是服务端的画质标签
     * （"normal"）。
     */
    val definition: String = "",
    val quality: String = "",
    val codec: String = "",
    val width: Int = 0,
    val height: Int = 0,
    /** Bitrate 的单位是 bit/s；Size 是文件大小，单位是字节。 */
    val bitrate: Long = 0L,
    val size: Long = 0L,
    /**
     * BackupURL 是同一文件的第二个 CDN 地址（BackupURLs 的首个，
     * 为旧调用方保留）；BackupURLs 是全部备用 CDN 地址（不含 URL
     * 本身、已去重），下载传输在主地址限速/失败时逐个轮换。
     */
    val url: String = "",
    val backupUrl: String = "",
    val backupUrls: List<String> = emptyList(),
    /** HLS 标记 m3u8 播放列表；Dash 标记分段（DASH）的表示形式。 */
    val hls: Boolean = false,
    val dash: Boolean = false,
    val protected: Boolean = false,
    /** Encryption 是受保护流的加密方案，例如 "cenc-aes-ctr"。 */
    val encryption: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("definition", definition)
        put("quality", quality)
        put("codec", codec)
        put("width", width)
        put("height", height)
        put("bitrate", bitrate)
        put("size", size)
        put("url", url)
        put("backup_url", backupUrl)
        put("backup_urls", JSONArray(backupUrls))
        put("hls", hls)
        put("dash", dash)
        put("protected", protected)
        put("encryption", encryption)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): Stream = Stream(
            definition = o.opt("definition").asString(),
            quality = o.opt("quality").asString(),
            codec = o.opt("codec").asString(),
            width = o.opt("width").asInt(),
            height = o.opt("height").asInt(),
            bitrate = o.opt("bitrate").asLong(),
            size = o.opt("size").asLong(),
            url = o.opt("url").asString(),
            backupUrl = o.opt("backup_url").asString(),
            backupUrls = o.opt("backup_urls").asList { it.asString() },
            hls = o.opt("hls").asBoolean(),
            dash = o.opt("dash").asBoolean(),
            protected = o.opt("protected").asBoolean(),
            encryption = o.opt("encryption").asString(),
        )
    }
}

/**
 * Suggestion 是一条搜索建议。Text 是搜索框显示的文本；
 * Keyword 是它提交的内容（直达行为内容 ID）。
 */
data class Suggestion(
    val text: String = "",
    val keyword: String = "",
    /** Kind 是服务端的行类型，原样透传。 */
    val kind: Int = 0,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("text", text)
        put("keyword", keyword)
        put("kind", kind)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): Suggestion = Suggestion(
            text = o.opt("text").asString(),
            keyword = o.opt("keyword").asString(),
            kind = o.opt("kind").asInt(),
        )
    }
}

/** ToneEntry 是音色表里的一条可选音色。 */
data class ToneEntry(
    /** ID 是 TTS 音色 id（>0）；真人主播条目为 0。 */
    val id: Int = 0,
    /** Title 是展示名：TTS 如「成熟大叔音升级版」，真人如「主播：海风飨风林」。 */
    val title: String = "",
    /** Description 是 TTS 音色的风格短描述（如「超自然」），真人条目为空。 */
    val description: String = "",
    /** Badge 是 TTS 音色的角标（如「多角色」），无角标时为空。 */
    val badge: String = "",
    /**
     * Human 表示真人主播条目：收听它要切到 ABookID 那本有声书以
     * tone_id=0 播放（章节按序号与小说对齐）。TTS 条目为 false，
     * 直接在小说 id 上以 tone_id=ID 播放。
     */
    val human: Boolean = false,
    /** ABookID 是真人主播的有声书 id；TTS 条目为空。 */
    val abookId: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("id", id)
        put("title", title)
        put("description", description)
        put("badge", badge)
        put("human", human)
        put("abook_id", abookId)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): ToneEntry = ToneEntry(
            id = o.opt("id").asInt(),
            title = o.opt("title").asString(),
            description = o.opt("description").asString(),
            badge = o.opt("badge").asString(),
            human = o.opt("human").asBoolean(),
            abookId = o.opt("abook_id").asString(),
        )
    }
}

/**
 * ToneInfo 是有声书的音色信息：这本书是否有可播的音色，
 * 以及（当本书本身是有声书时）它对应的小说 book_id。
 */
data class ToneInfo(
    val relateNovelId: String = "",
    val hasTones: Boolean = false,
    /**
     * HasAudioTones 表示本书有真人主播录制音色（audio_tones 非空）：
     * 这类书 playinfo 用 tone_id=0 即主播原声。
     */
    val hasAudioTones: Boolean = false,
    /**
     * RecommendTone 是服务端推荐的 TTS 音色 id（recommend_tone）；
     * 纯 TTS 书没有 0 号音色，playinfo 必须传真实音色 id。
     */
    val recommendTone: Int = 0,
    /** TTSToneIDs 是本书可用的 TTS 音色 id 列表（tts_tones）。 */
    val ttsToneIds: List<Int> = emptyList(),
    /**
     * Tones 是完整的音色表（真人主播在前、TTS 在后），带名称，供
     * 调用方做音色选择。注意音色表要查「小说 id」的那份：小说的真人
     * 主播是独立的有声书（ABookID），TTS 音色挂在小说 id 下；有声书
     * 自身的音色表里 audio_tones 只含它自己。
     */
    val tones: List<ToneEntry> = emptyList(),
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("relate_novel_id", relateNovelId)
        put("has_tones", hasTones)
        put("has_audio_tones", hasAudioTones)
        put("recommend_tone", recommendTone)
        put("tts_tone_ids", JSONArray(ttsToneIds))
        put("tones", JSONArray(tones.map { it.toJson() }))
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): ToneInfo = ToneInfo(
            relateNovelId = o.opt("relate_novel_id").asString(),
            hasTones = o.opt("has_tones").asBoolean(),
            hasAudioTones = o.opt("has_audio_tones").asBoolean(),
            recommendTone = o.opt("recommend_tone").asInt(),
            ttsToneIds = o.opt("tts_tone_ids").asList { it.asInt() },
            tones = o.opt("tones").asList { ToneEntry.fromJson(it.asObject()) },
        )
    }
}

/** Work 是某人出演的一部短剧。 */
data class Work(
    val seriesId: String = "",
    val title: String = "",
    val description: String = "",
    val coverUrl: String = "",
    val coverExpiresAt: String = "",
    val episodeCount: Int = 0,
    /** Tags 是卡片上的各行，例如 "爱情" 和 "70集"。 */
    val tags: List<String> = emptyList(),
    /** Heat 是短剧的原始热度分；Plays 是其播放量。 */
    val heat: Long = 0L,
    val plays: Long = 0L,
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("series_id", seriesId)
        put("title", title)
        put("description", description)
        put("cover_url", coverUrl)
        put("cover_expires_at", coverExpiresAt)
        put("episode_count", episodeCount)
        put("tags", JSONArray(tags))
        put("heat", heat)
        put("plays", plays)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): Work = Work(
            seriesId = o.opt("series_id").asString(),
            title = o.opt("title").asString(),
            description = o.opt("description").asString(),
            coverUrl = o.opt("cover_url").asString(),
            coverExpiresAt = o.opt("cover_expires_at").asString(),
            episodeCount = o.opt("episode_count").asInt(),
            tags = o.opt("tags").asList { it.asString() },
            heat = o.opt("heat").asLong(),
            plays = o.opt("plays").asLong(),
        )
    }
}

/** WorkPage 是某人作品的一页（主页上的剧作）。 */
data class WorkPage(
    val items: List<Work> = emptyList(),
    val hasMore: Boolean = false,
    val cursor: String = "",
) {
    /** 编码成与 Go SDK 相同的 JSON。 */
    fun toJson(): JSONObject = JSONObject().apply {
        put("items", JSONArray(items.map { it.toJson() }))
        put("has_more", hasMore)
        put("cursor", cursor)
    }

    companion object {
        /** 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。 */
        fun fromJson(o: JSONObject): WorkPage = WorkPage(
            items = o.opt("items").asList { Work.fromJson(it.asObject()) },
            hasMore = o.opt("has_more").asBoolean(),
            cursor = o.opt("cursor").asString(),
        )
    }
}

/**
 * DiscoverOptions 选择一个发现页。Channel 是书城频道名，空频道即推荐。
 * Cursor 是上一页给出的令牌。
 */
data class DiscoverOptions(
    val cursor: String? = null,
    val channel: String? = null,
) {
    internal fun toJson(): JSONObject = JSONObject().apply {
        cursor?.let { put("cursor", it) }
        channel?.let { put("channel", it) }
    }
}

/**
 * SearchOptions 选择一个搜索页。Tab 取值为综合、剧集、视频、讨论、小说、
 * 用户或听书，空 tab 即综合。Cursor 是下一个偏移量。
 */
data class SearchOptions(
    val cursor: String? = null,
    val pageSize: Int? = null,
    val tab: String? = null,
    /**
     * Filters 把综合 tab 收窄到 SearchFilter* 值；选多个时互相放宽。
     * 游标不携带这些筛选，所以要连同游标传入相同的筛选。
     */
    val filters: List<String>? = null,
) {
    internal fun toJson(): JSONObject = JSONObject().apply {
        cursor?.let { put("cursor", it) }
        pageSize?.let { put("pageSize", it) }
        tab?.let { put("tab", it) }
        filters?.let { put("filters", JSONArray(it)) }
    }
}

/** EpisodeOptions 选择一个分集页。游标不在第 1 阶段的范围内。 */
data class EpisodeOptions(
    val cursor: String? = null,
    val pageSize: Int? = null,
) {
    internal fun toJson(): JSONObject = JSONObject().apply {
        cursor?.let { put("cursor", it) }
        pageSize?.let { put("pageSize", it) }
    }
}

/**
 * DanmakuOptions 选择一页弹幕。
 *
 * Cursor 是上一页给出的令牌。Cursor 为空时，从 StartMs（这一集的播放位置，
 * 单位毫秒）读起，0 即开头；播放器拖动进度条后，用新的位置重新读。
 * 服务端从包含这个位置的那一段开始返回，所以第一页可能带着这个位置之前
 * 一点的弹幕。Cursor 和 StartMs 只能给一个。
 *
 * PageSize 是一页最多几条，0 取官方播放器的 90；服务端每页给出的条数有上限，
 * 再大也不会更多。
 */
data class DanmakuOptions(
    val cursor: String? = null,
    val startMs: Long? = null,
    val pageSize: Int? = null,
) {
    internal fun toJson(): JSONObject = JSONObject().apply {
        cursor?.let { put("cursor", it) }
        startMs?.let { put("startMs", it) }
        pageSize?.let { put("pageSize", it) }
    }
}

/**
 * LandingOptions 选择一个分类落地页。
 *
 * Tab 是 Categories 给出的 tab 值：8（全部，默认）、1（男生）或 0（女生）。
 * Filters 把 CategoryPage.Filters 中的筛选组键（book_status、sort_by、
 * sub_category、word_type）映射到该组的某个选项值。
 * Cursor 是上一页的 NextOffset。
 */
data class LandingOptions(
    val tab: String? = null,
    val filters: Map<String, String>? = null,
    val cursor: String? = null,
) {
    internal fun toJson(): JSONObject = JSONObject().apply {
        tab?.let { put("tab", it) }
        filters?.let { put("filters", JSONObject(it)) }
        cursor?.let { put("cursor", it) }
    }
}

/**
 * NewReleaseQuery 选择上新日历中的一天：Date 格式为 YYYYMMDD（空即今天），
 * Cursor 是上一页的 Cursor，它带有所在的日期。
 */
data class NewReleaseQuery(
    val date: String? = null,
    val cursor: String? = null,
) {
    internal fun toJson(): JSONObject = JSONObject().apply {
        date?.let { put("date", it) }
        cursor?.let { put("cursor", it) }
    }
}

/**
 * ShortFilterQuery 在筛选页（筛选）上挑选短剧。
 *
 * Selections 把 FilterRow.Key 映射到选中的选项 Values；缺省的行即全部。
 * Cursor 是上一页的 Cursor。
 */
data class ShortFilterQuery(
    val selections: Map<String, List<String>>? = null,
    val cursor: String? = null,
) {
    internal fun toJson(): JSONObject = JSONObject().apply {
        selections?.let { put("selections", JSONObject(it.mapValues { JSONArray(it.value) })) }
        cursor?.let { put("cursor", it) }
    }
}

/**
 * ShortRankQuery 选择一个短剧榜单。Content 是 RankContent ID（all、human、
 * comic_series_rank、ai_playlet、series_album；空即 all），
 * Board 是它的某个 RankBoard ID（空即服务端对该 content 的默认值）。
 * Cursor 是上一页的 Cursor。
 */
data class ShortRankQuery(
    val content: String? = null,
    val board: String? = null,
    val cursor: String? = null,
) {
    internal fun toJson(): JSONObject = JSONObject().apply {
        content?.let { put("content", it) }
        board?.let { put("board", it) }
        cursor?.let { put("cursor", it) }
    }
}

/**
 * CommentOptions 选择 comment/list 的一个时间窗口。StartOffsetMs 是窗口
 * 在分集时间轴上的起始毫秒（首窗为 0，之后用上一窗的 NextStartMs）；
 * Cursor 是上一窗给出的游标（首窗为空）；DurationMs 是分集总时长毫秒。
 */
data class CommentOptions(
    val startOffsetMs: Long? = null,
    val cursor: String? = null,
    val durationMs: Long? = null,
) {
    internal fun toJson(): JSONObject = JSONObject().apply {
        startOffsetMs?.let { put("startOffsetMs", it) }
        cursor?.let { put("cursor", it) }
        durationMs?.let { put("durationMs", it) }
    }
}

/**
 * PanelCommentOptions 是评论面板流的一页请求。Cursor 是上一页给出的
 * 游标（首页为空）；Count 是每页条数（<=0 时用官方默认 10）。
 */
data class PanelCommentOptions(
    val cursor: String? = null,
    val count: Int? = null,
) {
    internal fun toJson(): JSONObject = JSONObject().apply {
        cursor?.let { put("cursor", it) }
        count?.let { put("count", it) }
    }
}

/**
 * ReplyCommentOptions 是二级回复流的一页请求。Cursor 是上一页给出的
 * 游标（首页为空）；Count 是每页条数（<=0 时用官方默认 10）。
 */
data class ReplyCommentOptions(
    val cursor: String? = null,
    val count: Int? = null,
) {
    internal fun toJson(): JSONObject = JSONObject().apply {
        cursor?.let { put("cursor", it) }
        count?.let { put("count", it) }
    }
}

/**
 * SeriesReviewOptions 是剧评流的一页请求。Cursor 是上一页给出的游标
 * （首页为空，服务端原样回传）；Count 是每页条数（<=0 时用 10）；
 * TagID 非空时按该筛选标签过滤（extra.filter_tag 里的 tag_id）。
 */
data class SeriesReviewOptions(
    val cursor: String? = null,
    val count: Int? = null,
    val tagId: String? = null,
) {
    internal fun toJson(): JSONObject = JSONObject().apply {
        cursor?.let { put("cursor", it) }
        count?.let { put("count", it) }
        tagId?.let { put("tag_id", it) }
    }
}

/** SeriesReviewReplyOptions 是剧评二级回复流的一页请求。 */
data class SeriesReviewReplyOptions(
    val cursor: String? = null,
    val count: Int? = null,
) {
    internal fun toJson(): JSONObject = JSONObject().apply {
        cursor?.let { put("cursor", it) }
        count?.let { put("count", it) }
    }
}

/**
 * BookDirectoryOptions 是目录增量校验参数：填上次落盘的三个 md5
 * （BookDirectory 的 BookInfoMD5/CatalogMD5/ItemListMD5），命中的段
 * 服务端不再下发（见 model.BookDirectory）。全空 = 全量拉取。
 */
data class BookDirectoryOptions(
    val bookInfoMd5: String? = null,
    val catalogMd5: String? = null,
    val itemListMd5: String? = null,
) {
    internal fun toJson(): JSONObject = JSONObject().apply {
        bookInfoMd5?.let { put("book_info_md5", it) }
        catalogMd5?.let { put("catalog_md5", it) }
        itemListMd5?.let { put("item_list_md5", it) }
    }
}

/**
 * NovelCommentOptions 是书评/章评一页请求。Offset 是上一页给出的
 * NextOffset（首页 0）；Count <=0 时用 10。
 */
data class NovelCommentOptions(
    val offset: Int? = null,
    val count: Int? = null,
) {
    internal fun toJson(): JSONObject = JSONObject().apply {
        offset?.let { put("offset", it) }
        count?.let { put("count", it) }
    }
}

/**
 * NovelCommentReplyOptions 是二级/三级回复全量列表的一页请求。
 * Offset 是上一页给出的 NextOffset（首页 0）；Count <=0 时用 20
 * （服务端 50/页实测可取，热帖建议 50 减少往返）。ServiceID 取
 * 父条目的 ServiceID（书评实测 2、章评 4），服务端必传、缺失回
 * 101003；<=0 时按书评的 2 发送。
 */
data class NovelCommentReplyOptions(
    val offset: Int? = null,
    val count: Int? = null,
    val serviceId: Int? = null,
) {
    internal fun toJson(): JSONObject = JSONObject().apply {
        offset?.let { put("offset", it) }
        count?.let { put("count", it) }
        serviceId?.let { put("service_id", it) }
    }
}

/**
 * ShareInfoOptions 是 ShareInfo 的请求参数，口径对齐官方
 * Java 层构造（参考实现，未复制代码）：
 *   - 小说/有声：ShareType + GroupID=book_id 即可，官方不带
 *     entrance；有声另可带 ToneID。
 *   - 短剧：ShareTypeVideo + GroupID=series_id，另带 AlbumID、
 *     CurrentChapterID=当前集 episode_id、FirstChapterID=首集
 *     episode_id、Entrance（如 video_detail_share_button /
 *     video_player_share_button）、ShareTimestamp。
 */
data class ShareInfoOptions(
    val shareType: Int? = null,
    val groupId: String? = null,
    val albumId: String? = null,
    val currentChapterId: String? = null,
    val firstChapterId: String? = null,
    val entrance: String? = null,
    val toneId: Long? = null,
    val shareTimestamp: Long? = null,
    val shareChannel: String? = null,
    val onlyShareStatus: Boolean? = null,
    val itemId: String? = null,
    /**
     * VideoType 对齐官方 VideoDetailVideoType：0 Default、1 PUGC。
     * 官方短剧分享恒带（非 PUGC 为 0），故用指针区分未传与 0。
     */
    val videoType: Int? = null,
) {
    internal fun toJson(): JSONObject = JSONObject().apply {
        shareType?.let { put("share_type", it) }
        groupId?.let { put("group_id", it) }
        albumId?.let { put("album_id", it) }
        currentChapterId?.let { put("current_chapter_id", it) }
        firstChapterId?.let { put("first_chapter_id", it) }
        entrance?.let { put("entrance", it) }
        toneId?.let { put("tone_id", it) }
        shareTimestamp?.let { put("share_timestamp", it) }
        shareChannel?.let { put("share_channel", it) }
        onlyShareStatus?.let { put("only_share_status", it) }
        itemId?.let { put("item_id", it) }
        videoType?.let { put("video_type", it) }
    }
}
