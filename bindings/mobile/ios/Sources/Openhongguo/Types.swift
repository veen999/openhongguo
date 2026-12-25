// 由 go run ./bindings/mobile/gen 生成，请勿手工修改。

import Foundation

/// Album 是多季的合集，来自 /novel/player/album_detail/v1/。
public struct Album: Codable, Hashable, Sendable {
    public var id: String
    public var title: String
    public var description: String
    public var coverUrl: String
    public var coverExpiresAt: String
    public var seasonCount: Int
    public var seasons: [Season]

    public init(id: String = "", title: String = "", description: String = "", coverUrl: String = "", coverExpiresAt: String = "", seasonCount: Int = 0, seasons: [Season] = []) {
        self.id = id
        self.title = title
        self.description = description
        self.coverUrl = coverUrl
        self.coverExpiresAt = coverExpiresAt
        self.seasonCount = seasonCount
        self.seasons = seasons
    }

    enum CodingKeys: String, CodingKey {
        case id
        case title
        case description
        case coverUrl = "cover_url"
        case coverExpiresAt = "cover_expires_at"
        case seasonCount = "season_count"
        case seasons
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.id = try c.decodeIfPresent(String.self, forKey: .id) ?? ""
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.description = try c.decodeIfPresent(String.self, forKey: .description) ?? ""
        self.coverUrl = try c.decodeIfPresent(String.self, forKey: .coverUrl) ?? ""
        self.coverExpiresAt = try c.decodeIfPresent(String.self, forKey: .coverExpiresAt) ?? ""
        self.seasonCount = try c.decodeIfPresent(Int.self, forKey: .seasonCount) ?? 0
        self.seasons = try c.decodeIfPresent([Season].self, forKey: .seasons) ?? []
    }
}

/// BookAdaptation 是一本小说的一部改编作品（阅读器「更多改编」
/// recommend_data_plan source=5 的 show_type=376「关联作品」格
/// video_data 一条）：SeriesID 可直接进短剧详情；ContentType 是
/// 上游 content_type（1004=漫剧、1/7=短剧，见 ContentType 枚举）；
/// Score 是服务端评分原文（如 "8.3"，官方面板作推荐值展示）；
/// PlayCount 是 play_cnt；EpisodeCount 为 0 表示预约/未上线壳。
public struct BookAdaptation: Codable, Hashable, Sendable {
    public var seriesId: String
    public var title: String
    public var cover: String
    public var contentType: Int
    public var episodeCount: Int
    public var score: String
    public var playCount: Int
    public var vertical: Bool

    public init(seriesId: String = "", title: String = "", cover: String = "", contentType: Int = 0, episodeCount: Int = 0, score: String = "", playCount: Int = 0, vertical: Bool = false) {
        self.seriesId = seriesId
        self.title = title
        self.cover = cover
        self.contentType = contentType
        self.episodeCount = episodeCount
        self.score = score
        self.playCount = playCount
        self.vertical = vertical
    }

    enum CodingKeys: String, CodingKey {
        case seriesId = "series_id"
        case title
        case cover
        case contentType = "content_type"
        case episodeCount = "episode_count"
        case score
        case playCount = "play_count"
        case vertical
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.seriesId = try c.decodeIfPresent(String.self, forKey: .seriesId) ?? ""
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.cover = try c.decodeIfPresent(String.self, forKey: .cover) ?? ""
        self.contentType = try c.decodeIfPresent(Int.self, forKey: .contentType) ?? 0
        self.episodeCount = try c.decodeIfPresent(Int.self, forKey: .episodeCount) ?? 0
        self.score = try c.decodeIfPresent(String.self, forKey: .score) ?? ""
        self.playCount = try c.decodeIfPresent(Int.self, forKey: .playCount) ?? 0
        self.vertical = try c.decodeIfPresent(Bool.self, forKey: .vertical) ?? false
    }
}

/// BookDetail 是一本小说的详情本体（bookapi/detail/v1/，2026-12-23
/// 匿名实测 code=0；目录 all_items 的 book_info 同形）。
/// TotalPrice / IsPubPay 只是展示元数据：匿名正文全通实测已证它们
/// 不拦截阅读，不得用作门控或付费墙文案依据。
public struct BookDetail: Codable, Hashable, Sendable {
    public var id: String
    public var title: String
    public var author: String
    public var authorId: String
    public var authorAvatar: String
    public var abstract: String
    public var subAbstract: String
    public var cover: String
    public var detailCover: String
    public var category: String
    public var completeCategory: String
    public var tags: [String]
    public var genre: Int
    public var genreType: Int
    public var gender: Int
    /// CreationStatus / UpdateStatus / Status 原样透传上游状态码
    /// （creation_status / update_status / status），语义随书型而变，
    /// 调用方不要写死枚举文案之外的逻辑。
    public var creationStatus: Int
    public var updateStatus: Int
    public var status: Int
    public var serialCount: Int
    public var chapterNumber: Int
    public var wordNumber: Int
    public var readCount: Int
    public var readCountAll: Int
    /// ReadCountText / SubInfo 是上游原文案（如「1680人在读」）。
    public var readCountText: String
    public var subInfo: String
    public var score: Double
    public var scoreText: String
    /// FirstChapterItemID / LastChapterItemID 是首末章 item_id，
    /// 标题原样（禁止用序号合成「第N章」）。
    public var firstChapterItemId: String
    public var firstChapterTitle: String
    public var lastChapterItemId: String
    public var lastChapterTitle: String
    /// LastChapterUpdateTime 是 last_chapter_update_time（Unix 秒）。
    public var lastChapterUpdateTime: Int
    /// KeepPublishDays / LastPublishTime 是 keep_publish_days /
    /// last_publish_time：官方目录头行「连载至N章 · 连续更新N天」
    /// 的入参（TabCatalogFragment 传 isSerial/lastPublishTime/
    /// keepPublishDays/serialCount，2026-12-26 匿名实测连载书
    /// keep_publish_days=1018、完结书为 0 且无 keep_update_days）。
    /// CreationStatus 语义：0=已完结、1=连载中、4=停更
    /// （BookCreationStatus 枚举），isSerial 含停更与未知值。
    public var keepPublishDays: Int
    public var lastPublishTime: Int
    /// RelatedAudioBookID 是 related_audio_book_id（"0"/空 = 无独立
    /// 有声书；真人主播挂在该 id 下，见 ToneInfo）。
    public var relatedAudioBookId: String
    public var ttsStatus: Int
    /// Tones 是 tones 字段拆出的 TTS 音色 id（详情面口径，
    /// 完整音色表走 ToneInfo）。
    public var tones: [Int]
    public var totalPrice: Int
    public var isPubPay: Bool
    public var publisher: String
    public var isbn: String
    public var roles: [String]

    public init(id: String = "", title: String = "", author: String = "", authorId: String = "", authorAvatar: String = "", abstract: String = "", subAbstract: String = "", cover: String = "", detailCover: String = "", category: String = "", completeCategory: String = "", tags: [String] = [], genre: Int = 0, genreType: Int = 0, gender: Int = 0, creationStatus: Int = 0, updateStatus: Int = 0, status: Int = 0, serialCount: Int = 0, chapterNumber: Int = 0, wordNumber: Int = 0, readCount: Int = 0, readCountAll: Int = 0, readCountText: String = "", subInfo: String = "", score: Double = 0, scoreText: String = "", firstChapterItemId: String = "", firstChapterTitle: String = "", lastChapterItemId: String = "", lastChapterTitle: String = "", lastChapterUpdateTime: Int = 0, keepPublishDays: Int = 0, lastPublishTime: Int = 0, relatedAudioBookId: String = "", ttsStatus: Int = 0, tones: [Int] = [], totalPrice: Int = 0, isPubPay: Bool = false, publisher: String = "", isbn: String = "", roles: [String] = []) {
        self.id = id
        self.title = title
        self.author = author
        self.authorId = authorId
        self.authorAvatar = authorAvatar
        self.abstract = abstract
        self.subAbstract = subAbstract
        self.cover = cover
        self.detailCover = detailCover
        self.category = category
        self.completeCategory = completeCategory
        self.tags = tags
        self.genre = genre
        self.genreType = genreType
        self.gender = gender
        self.creationStatus = creationStatus
        self.updateStatus = updateStatus
        self.status = status
        self.serialCount = serialCount
        self.chapterNumber = chapterNumber
        self.wordNumber = wordNumber
        self.readCount = readCount
        self.readCountAll = readCountAll
        self.readCountText = readCountText
        self.subInfo = subInfo
        self.score = score
        self.scoreText = scoreText
        self.firstChapterItemId = firstChapterItemId
        self.firstChapterTitle = firstChapterTitle
        self.lastChapterItemId = lastChapterItemId
        self.lastChapterTitle = lastChapterTitle
        self.lastChapterUpdateTime = lastChapterUpdateTime
        self.keepPublishDays = keepPublishDays
        self.lastPublishTime = lastPublishTime
        self.relatedAudioBookId = relatedAudioBookId
        self.ttsStatus = ttsStatus
        self.tones = tones
        self.totalPrice = totalPrice
        self.isPubPay = isPubPay
        self.publisher = publisher
        self.isbn = isbn
        self.roles = roles
    }

    enum CodingKeys: String, CodingKey {
        case id
        case title
        case author
        case authorId = "author_id"
        case authorAvatar = "author_avatar"
        case abstract
        case subAbstract = "sub_abstract"
        case cover
        case detailCover = "detail_cover"
        case category
        case completeCategory = "complete_category"
        case tags
        case genre
        case genreType = "genre_type"
        case gender
        case creationStatus = "creation_status"
        case updateStatus = "update_status"
        case status
        case serialCount = "serial_count"
        case chapterNumber = "chapter_number"
        case wordNumber = "word_number"
        case readCount = "read_count"
        case readCountAll = "read_count_all"
        case readCountText = "read_count_text"
        case subInfo = "sub_info"
        case score
        case scoreText = "score_text"
        case firstChapterItemId = "first_chapter_item_id"
        case firstChapterTitle = "first_chapter_title"
        case lastChapterItemId = "last_chapter_item_id"
        case lastChapterTitle = "last_chapter_title"
        case lastChapterUpdateTime = "last_chapter_update_time"
        case keepPublishDays = "keep_publish_days"
        case lastPublishTime = "last_publish_time"
        case relatedAudioBookId = "related_audio_book_id"
        case ttsStatus = "tts_status"
        case tones
        case totalPrice = "total_price"
        case isPubPay = "is_pub_pay"
        case publisher
        case isbn
        case roles
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.id = try c.decodeIfPresent(String.self, forKey: .id) ?? ""
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.author = try c.decodeIfPresent(String.self, forKey: .author) ?? ""
        self.authorId = try c.decodeIfPresent(String.self, forKey: .authorId) ?? ""
        self.authorAvatar = try c.decodeIfPresent(String.self, forKey: .authorAvatar) ?? ""
        self.abstract = try c.decodeIfPresent(String.self, forKey: .abstract) ?? ""
        self.subAbstract = try c.decodeIfPresent(String.self, forKey: .subAbstract) ?? ""
        self.cover = try c.decodeIfPresent(String.self, forKey: .cover) ?? ""
        self.detailCover = try c.decodeIfPresent(String.self, forKey: .detailCover) ?? ""
        self.category = try c.decodeIfPresent(String.self, forKey: .category) ?? ""
        self.completeCategory = try c.decodeIfPresent(String.self, forKey: .completeCategory) ?? ""
        self.tags = try c.decodeIfPresent([String].self, forKey: .tags) ?? []
        self.genre = try c.decodeIfPresent(Int.self, forKey: .genre) ?? 0
        self.genreType = try c.decodeIfPresent(Int.self, forKey: .genreType) ?? 0
        self.gender = try c.decodeIfPresent(Int.self, forKey: .gender) ?? 0
        self.creationStatus = try c.decodeIfPresent(Int.self, forKey: .creationStatus) ?? 0
        self.updateStatus = try c.decodeIfPresent(Int.self, forKey: .updateStatus) ?? 0
        self.status = try c.decodeIfPresent(Int.self, forKey: .status) ?? 0
        self.serialCount = try c.decodeIfPresent(Int.self, forKey: .serialCount) ?? 0
        self.chapterNumber = try c.decodeIfPresent(Int.self, forKey: .chapterNumber) ?? 0
        self.wordNumber = try c.decodeIfPresent(Int.self, forKey: .wordNumber) ?? 0
        self.readCount = try c.decodeIfPresent(Int.self, forKey: .readCount) ?? 0
        self.readCountAll = try c.decodeIfPresent(Int.self, forKey: .readCountAll) ?? 0
        self.readCountText = try c.decodeIfPresent(String.self, forKey: .readCountText) ?? ""
        self.subInfo = try c.decodeIfPresent(String.self, forKey: .subInfo) ?? ""
        self.score = try c.decodeIfPresent(Double.self, forKey: .score) ?? 0
        self.scoreText = try c.decodeIfPresent(String.self, forKey: .scoreText) ?? ""
        self.firstChapterItemId = try c.decodeIfPresent(String.self, forKey: .firstChapterItemId) ?? ""
        self.firstChapterTitle = try c.decodeIfPresent(String.self, forKey: .firstChapterTitle) ?? ""
        self.lastChapterItemId = try c.decodeIfPresent(String.self, forKey: .lastChapterItemId) ?? ""
        self.lastChapterTitle = try c.decodeIfPresent(String.self, forKey: .lastChapterTitle) ?? ""
        self.lastChapterUpdateTime = try c.decodeIfPresent(Int.self, forKey: .lastChapterUpdateTime) ?? 0
        self.keepPublishDays = try c.decodeIfPresent(Int.self, forKey: .keepPublishDays) ?? 0
        self.lastPublishTime = try c.decodeIfPresent(Int.self, forKey: .lastPublishTime) ?? 0
        self.relatedAudioBookId = try c.decodeIfPresent(String.self, forKey: .relatedAudioBookId) ?? ""
        self.ttsStatus = try c.decodeIfPresent(Int.self, forKey: .ttsStatus) ?? 0
        self.tones = try c.decodeIfPresent([Int].self, forKey: .tones) ?? []
        self.totalPrice = try c.decodeIfPresent(Int.self, forKey: .totalPrice) ?? 0
        self.isPubPay = try c.decodeIfPresent(Bool.self, forKey: .isPubPay) ?? false
        self.publisher = try c.decodeIfPresent(String.self, forKey: .publisher) ?? ""
        self.isbn = try c.decodeIfPresent(String.self, forKey: .isbn) ?? ""
        self.roles = try c.decodeIfPresent([String].self, forKey: .roles) ?? []
    }
}

/// BookDirectory 是 directory/all_items/v1/ 的结果：整本目录一次下发。
/// 带 md5 回传（BookDirectoryOptions）时，命中的段服务端不再下发：
/// ItemListHit 为真时 Chapters 为空、CatalogHit 为真时 Volumes 为空，
/// 调用方应保留本地快照；BookInfo 段实测不命中（计数易变），
/// Book 恒有值。三个 MD5 是本次 field_cache_status 给出的新值，
/// 落盘后下次回传；注意命中段不回 md5（为空），此时保留旧值，
/// 且 item 段 md5 实测在两个值间交替，偶发不命中属正常、
/// 以返回的章节为准刷新快照即可（2026-12-23 实测）。
public struct BookDirectory: Codable, Hashable, Sendable {
    public var book: BookDetail?
    public var chapters: [Chapter]
    public var volumes: [BookVolume]
    public var bookInfoMd5: String
    public var catalogMd5: String
    public var itemListMd5: String
    public var bookInfoHit: Bool
    public var catalogHit: Bool
    public var itemListHit: Bool

    public init(book: BookDetail? = nil, chapters: [Chapter] = [], volumes: [BookVolume] = [], bookInfoMd5: String = "", catalogMd5: String = "", itemListMd5: String = "", bookInfoHit: Bool = false, catalogHit: Bool = false, itemListHit: Bool = false) {
        self.book = book
        self.chapters = chapters
        self.volumes = volumes
        self.bookInfoMd5 = bookInfoMd5
        self.catalogMd5 = catalogMd5
        self.itemListMd5 = itemListMd5
        self.bookInfoHit = bookInfoHit
        self.catalogHit = catalogHit
        self.itemListHit = itemListHit
    }

    enum CodingKeys: String, CodingKey {
        case book
        case chapters
        case volumes
        case bookInfoMd5 = "book_info_md5"
        case catalogMd5 = "catalog_md5"
        case itemListMd5 = "item_list_md5"
        case bookInfoHit = "book_info_hit"
        case catalogHit = "catalog_hit"
        case itemListHit = "item_list_hit"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.book = try c.decodeIfPresent(BookDetail.self, forKey: .book)
        self.chapters = try c.decodeIfPresent([Chapter].self, forKey: .chapters) ?? []
        self.volumes = try c.decodeIfPresent([BookVolume].self, forKey: .volumes) ?? []
        self.bookInfoMd5 = try c.decodeIfPresent(String.self, forKey: .bookInfoMd5) ?? ""
        self.catalogMd5 = try c.decodeIfPresent(String.self, forKey: .catalogMd5) ?? ""
        self.itemListMd5 = try c.decodeIfPresent(String.self, forKey: .itemListMd5) ?? ""
        self.bookInfoHit = try c.decodeIfPresent(Bool.self, forKey: .bookInfoHit) ?? false
        self.catalogHit = try c.decodeIfPresent(Bool.self, forKey: .catalogHit) ?? false
        self.itemListHit = try c.decodeIfPresent(Bool.self, forKey: .itemListHit) ?? false
    }
}

/// BookVolume 是目录分卷（catalog_data 一条，出版书有、网文为 null）。
public struct BookVolume: Codable, Hashable, Sendable {
    public var catalogId: String
    public var title: String
    public var itemIds: [String]

    public init(catalogId: String = "", title: String = "", itemIds: [String] = []) {
        self.catalogId = catalogId
        self.title = title
        self.itemIds = itemIds
    }

    enum CodingKeys: String, CodingKey {
        case catalogId = "catalog_id"
        case title
        case itemIds = "item_ids"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.catalogId = try c.decodeIfPresent(String.self, forKey: .catalogId) ?? ""
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.itemIds = try c.decodeIfPresent([String].self, forKey: .itemIds) ?? []
    }
}

/// CategoryPage 是一个分类落地页及其筛选项。
public struct CategoryPage: Codable, Hashable, Sendable {
    public var categoryId: String
    public var categoryName: String
    public var description: String
    public var filters: [FilterGroup]
    /// Tabs 是受众标签页（全部、男生、女生），每个 Value 是标签页类型编号；
    /// DefaultTab 是页面打开时所在的标签页类型。
    public var tabs: [FilterOption]
    public var defaultTab: Int
    public var items: [SeriesSummary]
    public var hasMore: Bool
    /// NextOffset 是下一页的偏移量，即 LandingOptions.Cursor 的值。
    public var nextOffset: Int

    public init(categoryId: String = "", categoryName: String = "", description: String = "", filters: [FilterGroup] = [], tabs: [FilterOption] = [], defaultTab: Int = 0, items: [SeriesSummary] = [], hasMore: Bool = false, nextOffset: Int = 0) {
        self.categoryId = categoryId
        self.categoryName = categoryName
        self.description = description
        self.filters = filters
        self.tabs = tabs
        self.defaultTab = defaultTab
        self.items = items
        self.hasMore = hasMore
        self.nextOffset = nextOffset
    }

    enum CodingKeys: String, CodingKey {
        case categoryId = "category_id"
        case categoryName = "category_name"
        case description
        case filters
        case tabs
        case defaultTab = "default_tab"
        case items
        case hasMore = "has_more"
        case nextOffset = "next_offset"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.categoryId = try c.decodeIfPresent(String.self, forKey: .categoryId) ?? ""
        self.categoryName = try c.decodeIfPresent(String.self, forKey: .categoryName) ?? ""
        self.description = try c.decodeIfPresent(String.self, forKey: .description) ?? ""
        self.filters = try c.decodeIfPresent([FilterGroup].self, forKey: .filters) ?? []
        self.tabs = try c.decodeIfPresent([FilterOption].self, forKey: .tabs) ?? []
        self.defaultTab = try c.decodeIfPresent(Int.self, forKey: .defaultTab) ?? 0
        self.items = try c.decodeIfPresent([SeriesSummary].self, forKey: .items) ?? []
        self.hasMore = try c.decodeIfPresent(Bool.self, forKey: .hasMore) ?? false
        self.nextOffset = try c.decodeIfPresent(Int.self, forKey: .nextOffset) ?? 0
    }
}

/// Chapter 是目录里的一章（directory/all_items 的 item_data_list 一条）。
/// Title 原样展示，禁止用列表序号合成「第N章」（书内编号与位置
/// 经常不一致，2026-12-20 探针实证）。
public struct Chapter: Codable, Hashable, Sendable {
    public var itemId: String
    public var title: String
    public var volumeName: String
    public var wordNumber: Int
    /// ContentMD5 / Version 是正文缓存失效键：任一变化才需重拉正文。
    /// Version 同时是段评 idea/list 的 item_version 必填参数
    /// （不带回 101003，2026-12-23 实测）。
    public var contentMd5: String
    public var version: String
    /// FirstPassTime 是 first_pass_time（Unix 秒）。
    public var firstPassTime: Int
    public var chapterType: Int
    /// NeedUnlock 只是信息角标：need_unlock 章匿名正文可读已实证，
    /// 不得据此禁用点击或显示付费墙。
    public var needUnlock: Bool
    public var isReview: Bool

    public init(itemId: String = "", title: String = "", volumeName: String = "", wordNumber: Int = 0, contentMd5: String = "", version: String = "", firstPassTime: Int = 0, chapterType: Int = 0, needUnlock: Bool = false, isReview: Bool = false) {
        self.itemId = itemId
        self.title = title
        self.volumeName = volumeName
        self.wordNumber = wordNumber
        self.contentMd5 = contentMd5
        self.version = version
        self.firstPassTime = firstPassTime
        self.chapterType = chapterType
        self.needUnlock = needUnlock
        self.isReview = isReview
    }

    enum CodingKeys: String, CodingKey {
        case itemId = "item_id"
        case title
        case volumeName = "volume_name"
        case wordNumber = "word_number"
        case contentMd5 = "content_md5"
        case version
        case firstPassTime = "first_pass_time"
        case chapterType = "chapter_type"
        case needUnlock = "need_unlock"
        case isReview = "is_review"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.itemId = try c.decodeIfPresent(String.self, forKey: .itemId) ?? ""
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.volumeName = try c.decodeIfPresent(String.self, forKey: .volumeName) ?? ""
        self.wordNumber = try c.decodeIfPresent(Int.self, forKey: .wordNumber) ?? 0
        self.contentMd5 = try c.decodeIfPresent(String.self, forKey: .contentMd5) ?? ""
        self.version = try c.decodeIfPresent(String.self, forKey: .version) ?? ""
        self.firstPassTime = try c.decodeIfPresent(Int.self, forKey: .firstPassTime) ?? 0
        self.chapterType = try c.decodeIfPresent(Int.self, forKey: .chapterType) ?? 0
        self.needUnlock = try c.decodeIfPresent(Bool.self, forKey: .needUnlock) ?? false
        self.isReview = try c.decodeIfPresent(Bool.self, forKey: .isReview) ?? false
    }
}

/// ChapterContent 是一章小说的正文，已经解密并解压。
/// HTML 是服务端给的章节 HTML（<article> 包裹，段落是 <blk> 元素），
/// Paragraphs 是从中按顺序抽出的纯文本段落，供不想解析 HTML 的调用方直接排版。
public struct ChapterContent: Codable, Hashable, Sendable {
    public var bookId: String
    public var itemId: String
    public var title: String
    public var html: String
    public var paragraphs: [String]
    /// CryptStatus 是 reader/full 的 crypt_status：0 正常加密下发，
    /// 2 表示内容键未注册/绑定失效（正文为 "Invalid"，SDK 已自愈
    /// 重注册重试后才返回成功；成功结果里通常为 0）。
    public var cryptStatus: Int
    /// CompressStatus 是 compress_status（压缩形态标记，原样透传）。
    public var compressStatus: Int
    /// FreeParaCount / ParaCount 是 free_para_nums / paragraphs_num：
    /// 免费段数小于总段数是试读截断的防御信号（匿名实测恒相等，
    /// 不得据此预设付费墙文案）。
    public var freeParaCount: Int
    public var paraCount: Int
    /// KeyVersion 是 key_version（内容键版本，原样透传）。
    public var keyVersion: Int
    /// AuthorSpeak 是正文内嵌的作者有话说（author_speak），
    /// 独立端点 ugc/item/author/speak 匿名恒空，只用这份。
    public var authorSpeak: String
    /// PrevItemID / NextItemID 是 novel_data 的 pre_item_id /
    /// next_item_id（翻章校验；目录顺序仍以 BookDirectory 为准）。
    public var prevItemId: String
    public var nextItemId: String
    /// Order / RealChapterOrder 是 novel_data 的 order /
    /// real_chapter_order（书内章节序，非列表位置）。
    public var order: Int
    public var realChapterOrder: Int
    public var progressRate: Double

    public init(bookId: String = "", itemId: String = "", title: String = "", html: String = "", paragraphs: [String] = [], cryptStatus: Int = 0, compressStatus: Int = 0, freeParaCount: Int = 0, paraCount: Int = 0, keyVersion: Int = 0, authorSpeak: String = "", prevItemId: String = "", nextItemId: String = "", order: Int = 0, realChapterOrder: Int = 0, progressRate: Double = 0) {
        self.bookId = bookId
        self.itemId = itemId
        self.title = title
        self.html = html
        self.paragraphs = paragraphs
        self.cryptStatus = cryptStatus
        self.compressStatus = compressStatus
        self.freeParaCount = freeParaCount
        self.paraCount = paraCount
        self.keyVersion = keyVersion
        self.authorSpeak = authorSpeak
        self.prevItemId = prevItemId
        self.nextItemId = nextItemId
        self.order = order
        self.realChapterOrder = realChapterOrder
        self.progressRate = progressRate
    }

    enum CodingKeys: String, CodingKey {
        case bookId = "book_id"
        case itemId = "item_id"
        case title
        case html
        case paragraphs
        case cryptStatus = "crypt_status"
        case compressStatus = "compress_status"
        case freeParaCount = "free_para_count"
        case paraCount = "para_count"
        case keyVersion = "key_version"
        case authorSpeak = "author_speak"
        case prevItemId = "prev_item_id"
        case nextItemId = "next_item_id"
        case order
        case realChapterOrder = "real_chapter_order"
        case progressRate = "progress_rate"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.bookId = try c.decodeIfPresent(String.self, forKey: .bookId) ?? ""
        self.itemId = try c.decodeIfPresent(String.self, forKey: .itemId) ?? ""
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.html = try c.decodeIfPresent(String.self, forKey: .html) ?? ""
        self.paragraphs = try c.decodeIfPresent([String].self, forKey: .paragraphs) ?? []
        self.cryptStatus = try c.decodeIfPresent(Int.self, forKey: .cryptStatus) ?? 0
        self.compressStatus = try c.decodeIfPresent(Int.self, forKey: .compressStatus) ?? 0
        self.freeParaCount = try c.decodeIfPresent(Int.self, forKey: .freeParaCount) ?? 0
        self.paraCount = try c.decodeIfPresent(Int.self, forKey: .paraCount) ?? 0
        self.keyVersion = try c.decodeIfPresent(Int.self, forKey: .keyVersion) ?? 0
        self.authorSpeak = try c.decodeIfPresent(String.self, forKey: .authorSpeak) ?? ""
        self.prevItemId = try c.decodeIfPresent(String.self, forKey: .prevItemId) ?? ""
        self.nextItemId = try c.decodeIfPresent(String.self, forKey: .nextItemId) ?? ""
        self.order = try c.decodeIfPresent(Int.self, forKey: .order) ?? 0
        self.realChapterOrder = try c.decodeIfPresent(Int.self, forKey: .realChapterOrder) ?? 0
        self.progressRate = try c.decodeIfPresent(Double.self, forKey: .progressRate) ?? 0
    }
}

/// ChapterSummary 是目录「详细（显示摘要）」模式的一章摘要
/// （reader/item_summary/mget/v1/ 的 summary_item_data 一条，
/// 官方 CatalogAigcHelper 以 100 章/批拉取；2026-12-26 匿名实测
/// code=0、每章约 300 字、返回顺序与请求顺序无关、按 ItemID 对齐）。
/// IsReview 为真时官方不展示该摘要（审核中），调用方应同样隐藏。
public struct ChapterSummary: Codable, Hashable, Sendable {
    public var itemId: String
    public var summary: String
    public var isReview: Bool

    public init(itemId: String = "", summary: String = "", isReview: Bool = false) {
        self.itemId = itemId
        self.summary = summary
        self.isReview = isReview
    }

    enum CodingKeys: String, CodingKey {
        case itemId = "item_id"
        case summary
        case isReview = "is_review"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.itemId = try c.decodeIfPresent(String.self, forKey: .itemId) ?? ""
        self.summary = try c.decodeIfPresent(String.self, forKey: .summary) ?? ""
        self.isReview = try c.decodeIfPresent(Bool.self, forKey: .isReview) ?? false
    }
}

/// CommentImage 是评论/剧评/书评里的一张附图（表情包贴纸或配图，官方
/// SaaSComment 的 image_data）：URL 是列表展示用的缩略图（commentapi
/// 的 image_data_list.image_data[].web_uri，300 宽；小说 ugc 的
/// image_data[].web_uri / image_url[] 同口径），FullURL 是点开看大图
/// 的原图（expand_web_url / expand_image_url[]，缺失时与 URL 相同）。
/// 两者都是带签名的 .heic 链接（有过期时间），Width/Height 是原图
/// 尺寸，服务端给了才填（小说 ugc 实测为 0）。纯贴纸评论正文为空、
/// 只有 Images，调用方不能按 Text 为空丢弃整条。
public struct CommentImage: Codable, Hashable, Sendable {
    public var url: String
    public var fullUrl: String
    public var width: Int
    public var height: Int

    public init(url: String = "", fullUrl: String = "", width: Int = 0, height: Int = 0) {
        self.url = url
        self.fullUrl = fullUrl
        self.width = width
        self.height = height
    }

    enum CodingKeys: String, CodingKey {
        case url
        case fullUrl = "full_url"
        case width
        case height
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.url = try c.decodeIfPresent(String.self, forKey: .url) ?? ""
        self.fullUrl = try c.decodeIfPresent(String.self, forKey: .fullUrl) ?? ""
        self.width = try c.decodeIfPresent(Int.self, forKey: .width) ?? 0
        self.height = try c.decodeIfPresent(Int.self, forKey: .height) ?? 0
    }
}

/// CommentItem 是评论/弹幕一体流（comment_type 20）里的一条。
/// Text 是正文，OffsetMs 是它在分集时间轴上的毫秒位置（弹幕形态），
/// DiggCount 是点赞数（评论形态按它降序排列）。上游不下发昵称和头像，
/// 只有 UserID；显示名由调用方按需生成（例如「剧友」加 UserID 后 4 位）。
public struct CommentItem: Codable, Hashable, Sendable {
    public var text: String
    public var userId: String
    public var diggCount: Int
    public var offsetMs: Int

    public init(text: String = "", userId: String = "", diggCount: Int = 0, offsetMs: Int = 0) {
        self.text = text
        self.userId = userId
        self.diggCount = diggCount
        self.offsetMs = offsetMs
    }

    enum CodingKeys: String, CodingKey {
        case text
        case userId = "user_id"
        case diggCount = "digg_count"
        case offsetMs = "offset_ms"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.text = try c.decodeIfPresent(String.self, forKey: .text) ?? ""
        self.userId = try c.decodeIfPresent(String.self, forKey: .userId) ?? ""
        self.diggCount = try c.decodeIfPresent(Int.self, forKey: .diggCount) ?? 0
        self.offsetMs = try c.decodeIfPresent(Int.self, forKey: .offsetMs) ?? 0
    }
}

/// CommentPage 是 comment/list 的一个时间窗口。Cursor 是服务端给出的
/// 同窗口续页游标；NextStartMs 是下一窗口的起始毫秒，调用方把它和
/// Cursor 一起传回 CommentOptions 即可继续翻页。ReportedCount 是
/// 服务端在游标里自报的弹幕总数，匿名身份实际下发的条数可能少于它；
/// 游标里没有这个数时为 0。
public struct CommentPage: Codable, Hashable, Sendable {
    public var items: [CommentItem]
    public var cursor: String
    public var nextStartMs: Int
    public var hasMore: Bool
    public var reportedCount: Int

    public init(items: [CommentItem] = [], cursor: String = "", nextStartMs: Int = 0, hasMore: Bool = false, reportedCount: Int = 0) {
        self.items = items
        self.cursor = cursor
        self.nextStartMs = nextStartMs
        self.hasMore = hasMore
        self.reportedCount = reportedCount
    }

    enum CodingKeys: String, CodingKey {
        case items
        case cursor
        case nextStartMs = "next_start_ms"
        case hasMore = "has_more"
        case reportedCount = "reported_count"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.items = try c.decodeIfPresent([CommentItem].self, forKey: .items) ?? []
        self.cursor = try c.decodeIfPresent(String.self, forKey: .cursor) ?? ""
        self.nextStartMs = try c.decodeIfPresent(Int.self, forKey: .nextStartMs) ?? 0
        self.hasMore = try c.decodeIfPresent(Bool.self, forKey: .hasMore) ?? false
        self.reportedCount = try c.decodeIfPresent(Int.self, forKey: .reportedCount) ?? 0
    }
}

/// CommentPanelItem 是官方评论面板流里的一条评论：带评论 id、作者昵称与
/// 头像、点赞数、回复数与发布时间（CreateTimestamp，Unix 秒，UI 据此
/// 做相对时间分档）。与 CommentItem（弹幕流派生，无昵称/头像、服务端
/// 采样）是两条不同的流，见 Client.CommentPanelList。
/// 回复流条目（CommentReplyList / SeriesReviewReplies）另带被回指认：
/// ReplyToCommentID 是根评论 id，ReplyToReplyID 是被回的具体回复 id
/// （二级为空、三级非空，三级之间互回也平铺在同一三级列表），
/// ReplyToUserID/ReplyToNickname 是被回者（reply_to_user_info，
/// 二级为空对象故为空串）。ReplyCount 是该条下挂的下一层回复数，
/// >0 时可用本条 id 再调一次回复流取三级（见 SeriesReviewReplies）。
public struct CommentPanelItem: Codable, Hashable, Sendable {
    public var id: String
    public var text: String
    public var userId: String
    public var nickname: String
    public var avatar: String
    public var diggCount: Int
    public var replyCount: Int
    public var createTimestamp: Int
    public var offsetMs: Int
    public var replyToCommentId: String
    public var replyToReplyId: String
    public var replyToUserId: String
    public var replyToNickname: String
    /// Images 是附图/表情包贴纸（common.content.image_data_list），
    /// 纯贴纸评论 Text 为空、只有这一项。
    public var images: [CommentImage]

    public init(id: String = "", text: String = "", userId: String = "", nickname: String = "", avatar: String = "", diggCount: Int = 0, replyCount: Int = 0, createTimestamp: Int = 0, offsetMs: Int = 0, replyToCommentId: String = "", replyToReplyId: String = "", replyToUserId: String = "", replyToNickname: String = "", images: [CommentImage] = []) {
        self.id = id
        self.text = text
        self.userId = userId
        self.nickname = nickname
        self.avatar = avatar
        self.diggCount = diggCount
        self.replyCount = replyCount
        self.createTimestamp = createTimestamp
        self.offsetMs = offsetMs
        self.replyToCommentId = replyToCommentId
        self.replyToReplyId = replyToReplyId
        self.replyToUserId = replyToUserId
        self.replyToNickname = replyToNickname
        self.images = images
    }

    enum CodingKeys: String, CodingKey {
        case id
        case text
        case userId = "user_id"
        case nickname
        case avatar
        case diggCount = "digg_count"
        case replyCount = "reply_count"
        case createTimestamp = "create_timestamp"
        case offsetMs = "offset_ms"
        case replyToCommentId = "reply_to_comment_id"
        case replyToReplyId = "reply_to_reply_id"
        case replyToUserId = "reply_to_user_id"
        case replyToNickname = "reply_to_nickname"
        case images
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.id = try c.decodeIfPresent(String.self, forKey: .id) ?? ""
        self.text = try c.decodeIfPresent(String.self, forKey: .text) ?? ""
        self.userId = try c.decodeIfPresent(String.self, forKey: .userId) ?? ""
        self.nickname = try c.decodeIfPresent(String.self, forKey: .nickname) ?? ""
        self.avatar = try c.decodeIfPresent(String.self, forKey: .avatar) ?? ""
        self.diggCount = try c.decodeIfPresent(Int.self, forKey: .diggCount) ?? 0
        self.replyCount = try c.decodeIfPresent(Int.self, forKey: .replyCount) ?? 0
        self.createTimestamp = try c.decodeIfPresent(Int.self, forKey: .createTimestamp) ?? 0
        self.offsetMs = try c.decodeIfPresent(Int.self, forKey: .offsetMs) ?? 0
        self.replyToCommentId = try c.decodeIfPresent(String.self, forKey: .replyToCommentId) ?? ""
        self.replyToReplyId = try c.decodeIfPresent(String.self, forKey: .replyToReplyId) ?? ""
        self.replyToUserId = try c.decodeIfPresent(String.self, forKey: .replyToUserId) ?? ""
        self.replyToNickname = try c.decodeIfPresent(String.self, forKey: .replyToNickname) ?? ""
        self.images = try c.decodeIfPresent([CommentImage].self, forKey: .images) ?? []
    }
}

/// CommentPanelPage 是评论面板流的一页。Cursor 传回
/// PanelCommentOptions 继续翻页，HasMore 为假即到底。Total 是
/// need_count 请求回的评论总数，服务端未给时为 0。
public struct CommentPanelPage: Codable, Hashable, Sendable {
    public var items: [CommentPanelItem]
    public var cursor: String
    public var hasMore: Bool
    public var total: Int

    public init(items: [CommentPanelItem] = [], cursor: String = "", hasMore: Bool = false, total: Int = 0) {
        self.items = items
        self.cursor = cursor
        self.hasMore = hasMore
        self.total = total
    }

    enum CodingKeys: String, CodingKey {
        case items
        case cursor
        case hasMore = "has_more"
        case total
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.items = try c.decodeIfPresent([CommentPanelItem].self, forKey: .items) ?? []
        self.cursor = try c.decodeIfPresent(String.self, forKey: .cursor) ?? ""
        self.hasMore = try c.decodeIfPresent(Bool.self, forKey: .hasMore) ?? false
        self.total = try c.decodeIfPresent(Int.self, forKey: .total) ?? 0
    }
}

/// ContentKey 是受保护播放模型的 CENC（cenc-aes-ctr）内容密钥，
/// 由 sdk.ContentKey 还原。
public struct ContentKey: Codable, Hashable, Sendable {
    /// Hex 是 16 字节 AES 密钥的小写十六进制形式，
    /// 即 ffmpeg 的 -decryption_key 和播放器的 ClearKey 配置接受的形式。
    public var key: String
    /// Version 是播放器在密钥旁读取的方案标记。
    public var version: String

    public init(key: String = "", version: String = "") {
        self.key = key
        self.version = version
    }

    enum CodingKeys: String, CodingKey {
        case key
        case version
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.key = try c.decodeIfPresent(String.self, forKey: .key) ?? ""
        self.version = try c.decodeIfPresent(String.self, forKey: .version) ?? ""
    }
}

/// ContentType 是视频的 content_type，
/// 取自 com.dragon.read.rpc.model.VideoContentType。
/// 官方 App 的枚举混用小数值和从 1000 起的一段数值；这里两者都复现。
public struct ContentType: RawRepresentable, Codable, Hashable, Sendable {
    public var rawValue: Int

    public init(rawValue: Int) {
        self.rawValue = rawValue
    }

    public static let unknown = ContentType(rawValue: 0)
    /// 真人短剧
    public static let shortSeries = ContentType(rawValue: 1)
    /// 场景剧
    public static let scenePlay = ContentType(rawValue: 2)
    /// 专家荐书
    public static let expertRecommend = ContentType(rawValue: 3)
    /// PPT 荐书
    public static let pptRecommend = ContentType(rawValue: 4)
    /// 电影
    public static let movie = ContentType(rawValue: 5)
    /// 电视剧
    public static let telePlay = ContentType(rawValue: 6)
    /// 短剧
    public static let shortPlay = ContentType(rawValue: 7)
    /// 投放素材
    public static let dropMaterial = ContentType(rawValue: 1000)
    /// PUGC
    public static let pugc = ContentType(rawValue: 1001)
    /// 虚拍短剧
    public static let unrealShortPlay = ContentType(rawValue: 1002)
    /// 合集
    public static let album = ContentType(rawValue: 1003)
    /// 漫剧（动态漫）
    public static let motionComic = ContentType(rawValue: 1004)
}

/// Danmaku 是一条弹幕。它不带发送者的身份。
public struct Danmaku: Codable, Hashable, Sendable {
    public var id: String
    public var text: String
    /// OffsetMS 是弹幕在分集里出现的时间，单位毫秒。
    public var offsetMs: Int
    /// CreatedAt 是发送时间。
    public var createdAt: String
    /// Likes 是点赞数；PlusOnes 是其他观众跟发 "+1" 的次数。
    public var likes: Int
    public var plusOnes: Int

    public init(id: String = "", text: String = "", offsetMs: Int = 0, createdAt: String = "", likes: Int = 0, plusOnes: Int = 0) {
        self.id = id
        self.text = text
        self.offsetMs = offsetMs
        self.createdAt = createdAt
        self.likes = likes
        self.plusOnes = plusOnes
    }

    enum CodingKeys: String, CodingKey {
        case id
        case text
        case offsetMs = "offset_ms"
        case createdAt = "created_at"
        case likes
        case plusOnes = "plus_ones"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.id = try c.decodeIfPresent(String.self, forKey: .id) ?? ""
        self.text = try c.decodeIfPresent(String.self, forKey: .text) ?? ""
        self.offsetMs = try c.decodeIfPresent(Int.self, forKey: .offsetMs) ?? 0
        self.createdAt = try c.decodeIfPresent(String.self, forKey: .createdAt) ?? ""
        self.likes = try c.decodeIfPresent(Int.self, forKey: .likes) ?? 0
        self.plusOnes = try c.decodeIfPresent(Int.self, forKey: .plusOnes) ?? 0
    }
}

/// DanmakuPage 是一集弹幕的一页：服务端按播放时间划出的一段（2026-11-11
/// 实测为 30 秒）。
public struct DanmakuPage: Codable, Hashable, Sendable {
    /// Items 按出现时间排序。这一段没有弹幕时为空，但 HasMore 仍可能为真。
    public var items: [Danmaku]
    /// StartMS 和 EndMS 是这一页覆盖的播放时间，单位毫秒。
    public var startMs: Int
    public var endMs: Int
    /// Total 是服务端统计的本集弹幕总数，服务端给出时才有（有些设备拿不到）。
    /// 服务端只下发其中精选的一部分，所以它通常远大于能取到的条数。
    public var total: Int
    public var hasMore: Bool
    public var cursor: String

    public init(items: [Danmaku] = [], startMs: Int = 0, endMs: Int = 0, total: Int = 0, hasMore: Bool = false, cursor: String = "") {
        self.items = items
        self.startMs = startMs
        self.endMs = endMs
        self.total = total
        self.hasMore = hasMore
        self.cursor = cursor
    }

    enum CodingKeys: String, CodingKey {
        case items
        case startMs = "start_ms"
        case endMs = "end_ms"
        case total
        case hasMore = "has_more"
        case cursor
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.items = try c.decodeIfPresent([Danmaku].self, forKey: .items) ?? []
        self.startMs = try c.decodeIfPresent(Int.self, forKey: .startMs) ?? 0
        self.endMs = try c.decodeIfPresent(Int.self, forKey: .endMs) ?? 0
        self.total = try c.decodeIfPresent(Int.self, forKey: .total) ?? 0
        self.hasMore = try c.decodeIfPresent(Bool.self, forKey: .hasMore) ?? false
        self.cursor = try c.decodeIfPresent(String.self, forKey: .cursor) ?? ""
    }
}

/// Device 是匿名身份出示的手机。注册请求体、
/// 每个请求的设备参数和 User-Agent 都描述它，所以一个设备 id 始终对应一个机型。
public struct Device: Codable, Hashable, Sendable {
    /// Brand 是 device_brand，也是制造商（"Xiaomi"）；Model 是机型代号，
    /// 作为 device_type、device_model 发送，也写进 User-Agent（"23127PN0CC"）。
    public var brand: String
    public var model: String
    /// OSVersion 是 Android 版本（"14"），OSAPI 是其 API 级别（34），
    /// Build 是 User-Agent 携带的构建 id（"UKQ1.230804.001"）。
    public var osVersion: String
    public var osApi: Int
    public var build: String
    /// Resolution 是 "height*width"，单位是像素；DPI 是屏幕密度，
    /// 单位是每英寸点数。
    public var resolution: String
    public var dpi: Int
    /// Pad 让设备以平板身份出现（dragon_device_type=pad）。
    public var pad: Bool
    /// Channel 是 App 构建上报的分发渠道（"xiaomi_8662_64" 来自小米应用商店）。
    public var channel: String

    public init(brand: String = "", model: String = "", osVersion: String = "", osApi: Int = 0, build: String = "", resolution: String = "", dpi: Int = 0, pad: Bool = false, channel: String = "") {
        self.brand = brand
        self.model = model
        self.osVersion = osVersion
        self.osApi = osApi
        self.build = build
        self.resolution = resolution
        self.dpi = dpi
        self.pad = pad
        self.channel = channel
    }

    enum CodingKeys: String, CodingKey {
        case brand
        case model
        case osVersion = "os_version"
        case osApi = "os_api"
        case build
        case resolution
        case dpi
        case pad
        case channel
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.brand = try c.decodeIfPresent(String.self, forKey: .brand) ?? ""
        self.model = try c.decodeIfPresent(String.self, forKey: .model) ?? ""
        self.osVersion = try c.decodeIfPresent(String.self, forKey: .osVersion) ?? ""
        self.osApi = try c.decodeIfPresent(Int.self, forKey: .osApi) ?? 0
        self.build = try c.decodeIfPresent(String.self, forKey: .build) ?? ""
        self.resolution = try c.decodeIfPresent(String.self, forKey: .resolution) ?? ""
        self.dpi = try c.decodeIfPresent(Int.self, forKey: .dpi) ?? 0
        self.pad = try c.decodeIfPresent(Bool.self, forKey: .pad) ?? false
        self.channel = try c.decodeIfPresent(String.self, forKey: .channel) ?? ""
    }
}

/// Episode 是一个公开列出的分集。Number 对调用方从 1 开始。
public struct Episode: Codable, Hashable, Sendable {
    public var id: String
    public var seriesId: String
    public var number: Int
    public var title: String
    public var durationMs: Int
    /// 服务端禁止播放该分集时，Playable 为 false（video_list[].disable_play）。
    public var playable: Bool
    /// Vertical 标记竖屏画幅的分集。
    public var vertical: Bool
    /// IsNew 标记本次更新中发布的分集。
    public var isNew: Bool
    /// CoverURL 是分集剧照；CoverExpiresAt 是它的签名过期时间。
    public var coverUrl: String
    public var coverExpiresAt: String
    /// ContentType 与 Series.ContentType 是同一枚举。
    public var contentType: ContentType
    /// CommentCount 和 DiggCount 是分集的计数。
    public var commentCount: Int
    public var diggCount: Int

    public init(id: String = "", seriesId: String = "", number: Int = 0, title: String = "", durationMs: Int = 0, playable: Bool = false, vertical: Bool = false, isNew: Bool = false, coverUrl: String = "", coverExpiresAt: String = "", contentType: ContentType = ContentType(rawValue: 0), commentCount: Int = 0, diggCount: Int = 0) {
        self.id = id
        self.seriesId = seriesId
        self.number = number
        self.title = title
        self.durationMs = durationMs
        self.playable = playable
        self.vertical = vertical
        self.isNew = isNew
        self.coverUrl = coverUrl
        self.coverExpiresAt = coverExpiresAt
        self.contentType = contentType
        self.commentCount = commentCount
        self.diggCount = diggCount
    }

    enum CodingKeys: String, CodingKey {
        case id
        case seriesId = "series_id"
        case number
        case title
        case durationMs = "duration_ms"
        case playable
        case vertical
        case isNew = "is_new"
        case coverUrl = "cover_url"
        case coverExpiresAt = "cover_expires_at"
        case contentType = "content_type"
        case commentCount = "comment_count"
        case diggCount = "digg_count"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.id = try c.decodeIfPresent(String.self, forKey: .id) ?? ""
        self.seriesId = try c.decodeIfPresent(String.self, forKey: .seriesId) ?? ""
        self.number = try c.decodeIfPresent(Int.self, forKey: .number) ?? 0
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.durationMs = try c.decodeIfPresent(Int.self, forKey: .durationMs) ?? 0
        self.playable = try c.decodeIfPresent(Bool.self, forKey: .playable) ?? false
        self.vertical = try c.decodeIfPresent(Bool.self, forKey: .vertical) ?? false
        self.isNew = try c.decodeIfPresent(Bool.self, forKey: .isNew) ?? false
        self.coverUrl = try c.decodeIfPresent(String.self, forKey: .coverUrl) ?? ""
        self.coverExpiresAt = try c.decodeIfPresent(String.self, forKey: .coverExpiresAt) ?? ""
        self.contentType = try c.decodeIfPresent(ContentType.self, forKey: .contentType) ?? ContentType(rawValue: 0)
        self.commentCount = try c.decodeIfPresent(Int.self, forKey: .commentCount) ?? 0
        self.diggCount = try c.decodeIfPresent(Int.self, forKey: .diggCount) ?? 0
    }
}

/// FilterGroup 是一个筛选维度（状态、排序、子分类、篇幅）。
public struct FilterGroup: Codable, Hashable, Sendable {
    /// Key 是该组设置的查询参数，例如 sort_by。
    public var key: String
    public var options: [FilterOption]

    public init(key: String = "", options: [FilterOption] = []) {
        self.key = key
        self.options = options
    }

    enum CodingKeys: String, CodingKey {
        case key
        case options
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.key = try c.decodeIfPresent(String.self, forKey: .key) ?? ""
        self.options = try c.decodeIfPresent([FilterOption].self, forKey: .options) ?? []
    }
}

/// FilterOption 是分类页上的一个可选值。
public struct FilterOption: Codable, Hashable, Sendable {
    /// Name 是显示的标签；Value 是查询选中它时发送的值。
    public var name: String
    public var value: String

    public init(name: String = "", value: String = "") {
        self.name = name
        self.value = value
    }

    enum CodingKeys: String, CodingKey {
        case name
        case value
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.name = try c.decodeIfPresent(String.self, forKey: .name) ?? ""
        self.value = try c.decodeIfPresent(String.self, forKey: .value) ?? ""
    }
}

/// FilterRow 是短剧筛选页的一个选择行。Key 是该行的 select_items 键（genre、
/// category_dim_theme、category_dim_role、category_dim_epoch、sort、gender、
/// online_time、creation_status）；选项的 Value 是查询所选的值。
/// 有哪些行取决于 genre。
public struct FilterRow: Codable, Hashable, Sendable {
    public var key: String
    public var name: String
    public var options: [FilterOption]

    public init(key: String = "", name: String = "", options: [FilterOption] = []) {
        self.key = key
        self.name = name
        self.options = options
    }

    enum CodingKeys: String, CodingKey {
        case key
        case name
        case options
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.key = try c.decodeIfPresent(String.self, forKey: .key) ?? ""
        self.name = try c.decodeIfPresent(String.self, forKey: .name) ?? ""
        self.options = try c.decodeIfPresent([FilterOption].self, forKey: .options) ?? []
    }
}

/// GuessDrama 是 506 里 507 子 cell 的一部短剧。
public struct GuessDrama: Codable, Hashable, Sendable {
    public var seriesId: String
    public var title: String
    /// Cover 是 507 下发的 .heic 封面（带签名的 fqnovelpic 链接，有过期时间）。
    public var cover: String
    /// RecText 是服务端原样下发的热度文案，如「7368万热度」，直接展示。
    public var recText: String
    public var score: String
    /// EpisodeCount 是集数；0 表示待上线（与 content_type=1007 同义）。
    public var episodeCount: Int
    /// Tags 是 category_schema 拆出的标签，App 取前 3 个展示。
    public var tags: [String]
    /// ContentType 是 507 的内容类型：1 真人剧、1004 漫剧、1007 待上线。
    public var contentType: Int
    /// Vertical 是竖屏剧：封面高比 3:4；横屏剧封面宽比 4:3。
    public var vertical: Bool
    /// Upcoming 是待上线（集数为 0 或 content_type=1007）。
    public var upcoming: Bool
    /// FallbackCover 是批量详情取到的 JPEG 封面：.heic 在真机上解不出来时兜底用。
    public var fallbackCover: String

    public init(seriesId: String = "", title: String = "", cover: String = "", recText: String = "", score: String = "", episodeCount: Int = 0, tags: [String] = [], contentType: Int = 0, vertical: Bool = false, upcoming: Bool = false, fallbackCover: String = "") {
        self.seriesId = seriesId
        self.title = title
        self.cover = cover
        self.recText = recText
        self.score = score
        self.episodeCount = episodeCount
        self.tags = tags
        self.contentType = contentType
        self.vertical = vertical
        self.upcoming = upcoming
        self.fallbackCover = fallbackCover
    }

    enum CodingKeys: String, CodingKey {
        case seriesId = "series_id"
        case title
        case cover
        case recText = "rec_text"
        case score
        case episodeCount = "episode_count"
        case tags
        case contentType = "content_type"
        case vertical
        case upcoming
        case fallbackCover = "fallback_cover"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.seriesId = try c.decodeIfPresent(String.self, forKey: .seriesId) ?? ""
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.cover = try c.decodeIfPresent(String.self, forKey: .cover) ?? ""
        self.recText = try c.decodeIfPresent(String.self, forKey: .recText) ?? ""
        self.score = try c.decodeIfPresent(String.self, forKey: .score) ?? ""
        self.episodeCount = try c.decodeIfPresent(Int.self, forKey: .episodeCount) ?? 0
        self.tags = try c.decodeIfPresent([String].self, forKey: .tags) ?? []
        self.contentType = try c.decodeIfPresent(Int.self, forKey: .contentType) ?? 0
        self.vertical = try c.decodeIfPresent(Bool.self, forKey: .vertical) ?? false
        self.upcoming = try c.decodeIfPresent(Bool.self, forKey: .upcoming) ?? false
        self.fallbackCover = try c.decodeIfPresent(String.self, forKey: .fallbackCover) ?? ""
    }
}

/// GuessImage 是图文帖的一张配图（img-list 的 datas[] 一项）。
public struct GuessImage: Codable, Hashable, Sendable {
    /// URL 是配图地址（datas[].web_url，签名的 .heic）。
    public var url: String
    /// FallbackURL 是同一张图的 datas[].web_uri（未签名 TOS 对象键），
    /// .heic 解不出来时兜底用，空表示没有。
    public var fallbackUrl: String
    /// Width/Height 是原图尺寸（datas[].width/height，接口给了才填）。
    public var width: Int
    public var height: Int

    public init(url: String = "", fallbackUrl: String = "", width: Int = 0, height: Int = 0) {
        self.url = url
        self.fallbackUrl = fallbackUrl
        self.width = width
        self.height = height
    }

    enum CodingKeys: String, CodingKey {
        case url
        case fallbackUrl = "fallback_url"
        case width
        case height
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.url = try c.decodeIfPresent(String.self, forKey: .url) ?? ""
        self.fallbackUrl = try c.decodeIfPresent(String.self, forKey: .fallbackUrl) ?? ""
        self.width = try c.decodeIfPresent(Int.self, forKey: .width) ?? 0
        self.height = try c.decodeIfPresent(Int.self, forKey: .height) ?? 0
    }
}

/// GuessMember 是帖子里的一部剧。
public struct GuessMember: Codable, Hashable, Sendable {
    public var seriesId: String
    public var title: String
    /// EpisodeCount 是集数。
    public var episodeCount: Int
    /// Cover 是批量详情取到的封面（JPEG）。
    public var cover: String
    /// Heat 是详情里的原始热度分（批量详情给了才填）。
    public var heat: Int
    /// Category 是分类副标题（批量详情 secondary_infos 中 data_type=3
    /// 的前两项以「·」连接，如「奇幻·系统」）；待上线成员常为空。
    public var category: String

    public init(seriesId: String = "", title: String = "", episodeCount: Int = 0, cover: String = "", heat: Int = 0, category: String = "") {
        self.seriesId = seriesId
        self.title = title
        self.episodeCount = episodeCount
        self.cover = cover
        self.heat = heat
        self.category = category
    }

    enum CodingKeys: String, CodingKey {
        case seriesId = "series_id"
        case title
        case episodeCount = "episode_count"
        case cover
        case heat
        case category
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.seriesId = try c.decodeIfPresent(String.self, forKey: .seriesId) ?? ""
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.episodeCount = try c.decodeIfPresent(Int.self, forKey: .episodeCount) ?? 0
        self.cover = try c.decodeIfPresent(String.self, forKey: .cover) ?? ""
        self.heat = try c.decodeIfPresent(Int.self, forKey: .heat) ?? 0
        self.category = try c.decodeIfPresent(String.self, forKey: .category) ?? ""
    }
}

/// GuessPost 是 plan 首屏 506 格里的一篇 557 图文帖（post_type=22）：
/// 标题、正文（按 skeleton 顺序）、配图、帖子里的剧。作者、点赞数、
/// 评论数接口里没有，不造假、不展示。504 剧单广场帖（cell/change 展
/// 开的全局池）不再经此返回。
public struct GuessPost: Codable, Hashable, Sendable {
    public var postId: String
    public var title: String
    /// Cover 是帖子的第一张 img-list 配图（.heic），剧单卡的封面就用它。
    public var cover: String
    /// FallbackCover 是同一张配图的未签名 bytedance 原图链接（datas[0].web_uri）：
    /// .heic 在真机上解不出来时兜底用，空表示没有。
    public var fallbackCover: String
    /// Images 是帖子全部配图，按 img-list 的 datas[] 原序；详情页轮播用。
    /// 实测一篇帖子一个 img-list 素材、datas[] 1–12 张，尺寸在每项的
    /// width/height（素材顶层恒为 0）。Cover/FallbackCover 即 Images[0]。
    public var images: [GuessImage]
    /// Segments 是正文段落，按 skeleton 里的出现顺序：文字段与配图交错。
    /// img-list 在此按 datas[] 展开成逐张 image 段，与 Images 同序。
    public var segments: [GuessSegment]
    /// Members 是帖子里的剧（series_card_id 批量换详情后），按帖子里的出现顺序。
    public var members: [GuessMember]

    public init(postId: String = "", title: String = "", cover: String = "", fallbackCover: String = "", images: [GuessImage] = [], segments: [GuessSegment] = [], members: [GuessMember] = []) {
        self.postId = postId
        self.title = title
        self.cover = cover
        self.fallbackCover = fallbackCover
        self.images = images
        self.segments = segments
        self.members = members
    }

    enum CodingKeys: String, CodingKey {
        case postId = "post_id"
        case title
        case cover
        case fallbackCover = "fallback_cover"
        case images
        case segments
        case members
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.postId = try c.decodeIfPresent(String.self, forKey: .postId) ?? ""
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.cover = try c.decodeIfPresent(String.self, forKey: .cover) ?? ""
        self.fallbackCover = try c.decodeIfPresent(String.self, forKey: .fallbackCover) ?? ""
        self.images = try c.decodeIfPresent([GuessImage].self, forKey: .images) ?? []
        self.segments = try c.decodeIfPresent([GuessSegment].self, forKey: .segments) ?? []
        self.members = try c.decodeIfPresent([GuessMember].self, forKey: .members) ?? []
    }
}

/// GuessSegment 是帖子正文的一段：文字或配图。
public struct GuessSegment: Codable, Hashable, Sendable {
    /// Kind 是段落类型："text" 文字、"image" 配图。
    public var kind: String
    /// Parts 是文字段的片段：普通文字与 #话题 交错，话题段橙色显示。
    public var parts: [GuessTextPart]
    /// URL 是配图的地址（img-list 的 web_url，.heic）。
    /// FallbackURL 是同一张配图的未签名原图链接（datas[0].web_uri），.heic 解不出来时兜底用。
    /// Width/Height 是原图尺寸（接口给了才填，供 App 按比例排版）。
    public var url: String
    public var fallbackUrl: String
    public var width: Int
    public var height: Int

    public init(kind: String = "", parts: [GuessTextPart] = [], url: String = "", fallbackUrl: String = "", width: Int = 0, height: Int = 0) {
        self.kind = kind
        self.parts = parts
        self.url = url
        self.fallbackUrl = fallbackUrl
        self.width = width
        self.height = height
    }

    enum CodingKeys: String, CodingKey {
        case kind
        case parts
        case url
        case fallbackUrl = "fallback_url"
        case width
        case height
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.kind = try c.decodeIfPresent(String.self, forKey: .kind) ?? ""
        self.parts = try c.decodeIfPresent([GuessTextPart].self, forKey: .parts) ?? []
        self.url = try c.decodeIfPresent(String.self, forKey: .url) ?? ""
        self.fallbackUrl = try c.decodeIfPresent(String.self, forKey: .fallbackUrl) ?? ""
        self.width = try c.decodeIfPresent(Int.self, forKey: .width) ?? 0
        self.height = try c.decodeIfPresent(Int.self, forKey: .height) ?? 0
    }
}

/// GuessTextPart 是文字段里的一个片段。
public struct GuessTextPart: Codable, Hashable, Sendable {
    public var text: String
    /// Topic 是 #话题：橙色显示，v1 不做点开动作。
    public var topic: Bool

    public init(text: String = "", topic: Bool = false) {
        self.text = text
        self.topic = topic
    }

    enum CodingKeys: String, CodingKey {
        case text
        case topic
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.text = try c.decodeIfPresent(String.self, forKey: .text) ?? ""
        self.topic = try c.decodeIfPresent(Bool.self, forKey: .topic) ?? false
    }
}

/// GuessYouLike 是详情页「猜你喜欢」区的一轮取回：plan（from=
/// detail_page_more_related + extra_params）取 506 格（507 短剧与
/// 557 图文帖混排），首轮再 cell/change 按官方 offset/session 线程
/// 拉一轮；续拉只走 cell/change 线程推进，has_more=false 即停。
/// Posts 只在
/// 首轮出现（plan 首屏的 557，整会话只拉一次，不重复请求）；Dramas
/// 是首轮 plan 的 507（按原序在前）加本轮 cell/change 新出的 507。
/// Order 是首轮混排顺序："d:<series_id>" 短剧、"p:<post_id>" 图文帖，
/// 按 plan 的 506 cell_data 原序，其后追加本轮 cell/change 新出的
/// 短剧；续拉轮次为空。推荐位每次轮换，不缓存。
public struct GuessYouLike: Codable, Hashable, Sendable {
    public var dramas: [GuessDrama]
    public var posts: [GuessPost]
    /// HasMore 是本轮之后服务端是否还有续拉内容（cell/change 的
    /// has_more；首轮 plan 格 has_more=false 但扩池续拉仍有内容时
    /// 也为 true）。App 以它判耗尽，不能只看本轮有没有新短剧：
    /// offset 前进的轮次可能整轮是已见/帖子，0 新不等于池尽。
    public var hasMore: Bool
    /// Order 是首轮混排顺序（见上）；续拉轮次为空。
    public var order: [String]

    public init(dramas: [GuessDrama] = [], posts: [GuessPost] = [], hasMore: Bool = false, order: [String] = []) {
        self.dramas = dramas
        self.posts = posts
        self.hasMore = hasMore
        self.order = order
    }

    enum CodingKeys: String, CodingKey {
        case dramas
        case posts
        case hasMore = "has_more"
        case order
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.dramas = try c.decodeIfPresent([GuessDrama].self, forKey: .dramas) ?? []
        self.posts = try c.decodeIfPresent([GuessPost].self, forKey: .posts) ?? []
        self.hasMore = try c.decodeIfPresent(Bool.self, forKey: .hasMore) ?? false
        self.order = try c.decodeIfPresent([String].self, forKey: .order) ?? []
    }
}

/// HotBoard 是一个热榜。作品榜（短剧热搜榜、漫剧热搜榜、短剧新剧榜）填充 Items；
/// 热点话题榜填充 Topics。出现哪些榜单因调用而异。
public struct HotBoard: Codable, Hashable, Sendable {
    public var name: String
    public var items: [HotItem]
    public var topics: [HotTopic]

    public init(name: String = "", items: [HotItem] = [], topics: [HotTopic] = []) {
        self.name = name
        self.items = items
        self.topics = topics
    }

    enum CodingKeys: String, CodingKey {
        case name
        case items
        case topics
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.name = try c.decodeIfPresent(String.self, forKey: .name) ?? ""
        self.items = try c.decodeIfPresent([HotItem].self, forKey: .items) ?? []
        self.topics = try c.decodeIfPresent([HotTopic].self, forKey: .topics) ?? []
    }
}

/// HotItem 是热榜上的一部作品，按榜单顺序排列。
public struct HotItem: Codable, Hashable, Sendable {
    /// Position 是在榜单上的名次，从 1 开始。
    public var position: Int
    public var seriesId: String
    public var title: String
    public var coverUrl: String
    public var coverExpiresAt: String
    public var episodeCount: Int
    public var contentType: ContentType
    /// SearchScore 是榜单自己的数值（"355万热搜值"，有时带 "·第1季"）；
    /// Heat 是作品的总热度（"4102万热度"）。
    public var searchScore: String
    public var heat: String
    /// Tag 是角标，例如新剧。
    public var tag: String

    public init(position: Int = 0, seriesId: String = "", title: String = "", coverUrl: String = "", coverExpiresAt: String = "", episodeCount: Int = 0, contentType: ContentType = ContentType(rawValue: 0), searchScore: String = "", heat: String = "", tag: String = "") {
        self.position = position
        self.seriesId = seriesId
        self.title = title
        self.coverUrl = coverUrl
        self.coverExpiresAt = coverExpiresAt
        self.episodeCount = episodeCount
        self.contentType = contentType
        self.searchScore = searchScore
        self.heat = heat
        self.tag = tag
    }

    enum CodingKeys: String, CodingKey {
        case position
        case seriesId = "series_id"
        case title
        case coverUrl = "cover_url"
        case coverExpiresAt = "cover_expires_at"
        case episodeCount = "episode_count"
        case contentType = "content_type"
        case searchScore = "search_score"
        case heat
        case tag
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.position = try c.decodeIfPresent(Int.self, forKey: .position) ?? 0
        self.seriesId = try c.decodeIfPresent(String.self, forKey: .seriesId) ?? ""
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.coverUrl = try c.decodeIfPresent(String.self, forKey: .coverUrl) ?? ""
        self.coverExpiresAt = try c.decodeIfPresent(String.self, forKey: .coverExpiresAt) ?? ""
        self.episodeCount = try c.decodeIfPresent(Int.self, forKey: .episodeCount) ?? 0
        self.contentType = try c.decodeIfPresent(ContentType.self, forKey: .contentType) ?? ContentType(rawValue: 0)
        self.searchScore = try c.decodeIfPresent(String.self, forKey: .searchScore) ?? ""
        self.heat = try c.decodeIfPresent(String.self, forKey: .heat) ?? ""
        self.tag = try c.decodeIfPresent(String.self, forKey: .tag) ?? ""
    }
}

/// HotSearch 是查询前的搜索页：猜你想搜一行，以及其下的热榜。
public struct HotSearch: Codable, Hashable, Sendable {
    public var guesses: [HotItem]
    public var boards: [HotBoard]

    public init(guesses: [HotItem] = [], boards: [HotBoard] = []) {
        self.guesses = guesses
        self.boards = boards
    }

    enum CodingKeys: String, CodingKey {
        case guesses
        case boards
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.guesses = try c.decodeIfPresent([HotItem].self, forKey: .guesses) ?? []
        self.boards = try c.decodeIfPresent([HotBoard].self, forKey: .boards) ?? []
    }
}

/// HotTopic 是热点话题榜的一项。Query 是它打开的搜索。
public struct HotTopic: Codable, Hashable, Sendable {
    public var id: String
    public var title: String
    public var query: String
    public var heat: String

    public init(id: String = "", title: String = "", query: String = "", heat: String = "") {
        self.id = id
        self.title = title
        self.query = query
        self.heat = heat
    }

    enum CodingKeys: String, CodingKey {
        case id
        case title
        case query
        case heat
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.id = try c.decodeIfPresent(String.self, forKey: .id) ?? ""
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.query = try c.decodeIfPresent(String.self, forKey: .query) ?? ""
        self.heat = try c.decodeIfPresent(String.self, forKey: .heat) ?? ""
    }
}

/// InfoKind 是 secondary_infos[].data_type，
/// 取自 com.dragon.read.rpc.model.SecondaryInfoDataType。
public struct InfoKind: RawRepresentable, Codable, Hashable, Sendable {
    public var rawValue: Int

    public init(rawValue: Int) {
        self.rawValue = rawValue
    }

    /// InfoSeasonOrder 是 "第 N 季" 那一行（实测值为 0）。
    public static let seasonOrder = InfoKind(rawValue: 0)
    /// InfoRecommendReason 是推荐理由。
    public static let recommendReason = InfoKind(rawValue: 1)
    /// InfoRankScore 是榜单名次。
    public static let rankScore = InfoKind(rawValue: 2)
    /// InfoCategory 是分类标签，例如 "末世"（实测值为 3）。
    public static let category = InfoKind(rawValue: 3)
    /// InfoScore 是用户评分。
    public static let score = InfoKind(rawValue: 4)
    /// InfoAuthorName 是作者名。
    public static let authorName = InfoKind(rawValue: 8)
    /// InfoTags 是标签列表。
    public static let tags = InfoKind(rawValue: 9)
    /// InfoCreationStatus 是连载中或已完结的说明。
    public static let creationStatus = InfoKind(rawValue: 11)
    /// InfoTwoActors 是演员行 "演员·A B"（实测值为 33）。
    public static let twoActors = InfoKind(rawValue: 33)
    /// InfoPlotTag 是剧情标签。
    public static let plotTag = InfoKind(rawValue: 40)
}

/// InfoRow 是 secondary_infos 的一项：详情页上带标签的一行。
public struct InfoRow: Codable, Hashable, Sendable {
    public var kind: InfoKind
    public var text: String
    /// Schema 是该行打开的应用内链接（如果有）。
    public var schema: String

    public init(kind: InfoKind = InfoKind(rawValue: 0), text: String = "", schema: String = "") {
        self.kind = kind
        self.text = text
        self.schema = schema
    }

    enum CodingKeys: String, CodingKey {
        case kind
        case text
        case schema
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.kind = try c.decodeIfPresent(InfoKind.self, forKey: .kind) ?? InfoKind(rawValue: 0)
        self.text = try c.decodeIfPresent(String.self, forKey: .text) ?? ""
        self.schema = try c.decodeIfPresent(String.self, forKey: .schema) ?? ""
    }
}

/// NewRelease 是上新日历中的一部作品：已上线（Online），
/// 或已预告在 PublishAt 上线。
public struct NewRelease: Codable, Hashable, Sendable {
    public var seriesId: String
    public var title: String
    public var description: String
    public var coverUrl: String
    public var coverExpiresAt: String
    public var episodeCount: Int
    /// 作品已上线时 Online 为 true；PublishAt 是预告作品的上线时间。
    public var online: Bool
    public var publishAt: String
    public var categories: [String]
    /// 已上线的作品 Heat 形如 "378万热度"，预告作品形如 "159.7万人预约"；
    /// Note 是预告文案（"预计10月26日上线"）。
    public var heat: String
    public var note: String
    /// Platform 是上游 video_platform：0=小说/有声书，1/2/3/4/5/1024=视频；
    /// 只有带 subscribe_data 的条目才有值，无该行时为 -1（未知）。
    public var platform: Int
    /// ContentType 是上游 content_type：1=真人短剧，1004=漫剧。
    public var contentType: Int
    /// BookExist 表示该条目同时存在书籍形态（多为有声书/小说信号）。
    public var bookExist: Bool

    public init(seriesId: String = "", title: String = "", description: String = "", coverUrl: String = "", coverExpiresAt: String = "", episodeCount: Int = 0, online: Bool = false, publishAt: String = "", categories: [String] = [], heat: String = "", note: String = "", platform: Int = 0, contentType: Int = 0, bookExist: Bool = false) {
        self.seriesId = seriesId
        self.title = title
        self.description = description
        self.coverUrl = coverUrl
        self.coverExpiresAt = coverExpiresAt
        self.episodeCount = episodeCount
        self.online = online
        self.publishAt = publishAt
        self.categories = categories
        self.heat = heat
        self.note = note
        self.platform = platform
        self.contentType = contentType
        self.bookExist = bookExist
    }

    enum CodingKeys: String, CodingKey {
        case seriesId = "series_id"
        case title
        case description
        case coverUrl = "cover_url"
        case coverExpiresAt = "cover_expires_at"
        case episodeCount = "episode_count"
        case online
        case publishAt = "publish_at"
        case categories
        case heat
        case note
        case platform
        case contentType = "content_type"
        case bookExist = "book_exist"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.seriesId = try c.decodeIfPresent(String.self, forKey: .seriesId) ?? ""
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.description = try c.decodeIfPresent(String.self, forKey: .description) ?? ""
        self.coverUrl = try c.decodeIfPresent(String.self, forKey: .coverUrl) ?? ""
        self.coverExpiresAt = try c.decodeIfPresent(String.self, forKey: .coverExpiresAt) ?? ""
        self.episodeCount = try c.decodeIfPresent(Int.self, forKey: .episodeCount) ?? 0
        self.online = try c.decodeIfPresent(Bool.self, forKey: .online) ?? false
        self.publishAt = try c.decodeIfPresent(String.self, forKey: .publishAt) ?? ""
        self.categories = try c.decodeIfPresent([String].self, forKey: .categories) ?? []
        self.heat = try c.decodeIfPresent(String.self, forKey: .heat) ?? ""
        self.note = try c.decodeIfPresent(String.self, forKey: .note) ?? ""
        self.platform = try c.decodeIfPresent(Int.self, forKey: .platform) ?? 0
        self.contentType = try c.decodeIfPresent(Int.self, forKey: .contentType) ?? 0
        self.bookExist = try c.decodeIfPresent(Bool.self, forKey: .bookExist) ?? false
    }
}

/// NewReleasePage 是上新日历中的一天。
public struct NewReleasePage: Codable, Hashable, Sendable {
    /// Date 是本次返回的日期（YYYYMMDD）；Dates 是日历提供的日期，
    /// 即今天前后各一周。
    public var date: String
    public var dates: [String]
    public var items: [NewRelease]
    public var hasMore: Bool
    public var cursor: String

    public init(date: String = "", dates: [String] = [], items: [NewRelease] = [], hasMore: Bool = false, cursor: String = "") {
        self.date = date
        self.dates = dates
        self.items = items
        self.hasMore = hasMore
        self.cursor = cursor
    }

    enum CodingKeys: String, CodingKey {
        case date
        case dates
        case items
        case hasMore = "has_more"
        case cursor
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.date = try c.decodeIfPresent(String.self, forKey: .date) ?? ""
        self.dates = try c.decodeIfPresent([String].self, forKey: .dates) ?? []
        self.items = try c.decodeIfPresent([NewRelease].self, forKey: .items) ?? []
        self.hasMore = try c.decodeIfPresent(Bool.self, forKey: .hasMore) ?? false
        self.cursor = try c.decodeIfPresent(String.self, forKey: .cursor) ?? ""
    }
}

/// Novel 是短剧改编自的小说。
public struct Novel: Codable, Hashable, Sendable {
    public var bookId: String
    /// Title 是小说本身的名称；ShortTitle 是它与短剧共用的名称。
    public var title: String
    public var shortTitle: String
    public var status: NovelStatus
    public var tags: [String]
    public var reads: Int
    public var coverUrl: String
    public var coverExpiresAt: String
    /// ShowAtEpisode 是播放器推荐该小说时所在的集数。
    public var showAtEpisode: Int

    public init(bookId: String = "", title: String = "", shortTitle: String = "", status: NovelStatus = NovelStatus(rawValue: 0), tags: [String] = [], reads: Int = 0, coverUrl: String = "", coverExpiresAt: String = "", showAtEpisode: Int = 0) {
        self.bookId = bookId
        self.title = title
        self.shortTitle = shortTitle
        self.status = status
        self.tags = tags
        self.reads = reads
        self.coverUrl = coverUrl
        self.coverExpiresAt = coverExpiresAt
        self.showAtEpisode = showAtEpisode
    }

    enum CodingKeys: String, CodingKey {
        case bookId = "book_id"
        case title
        case shortTitle = "short_title"
        case status
        case tags
        case reads
        case coverUrl = "cover_url"
        case coverExpiresAt = "cover_expires_at"
        case showAtEpisode = "show_at_episode"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.bookId = try c.decodeIfPresent(String.self, forKey: .bookId) ?? ""
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.shortTitle = try c.decodeIfPresent(String.self, forKey: .shortTitle) ?? ""
        self.status = try c.decodeIfPresent(NovelStatus.self, forKey: .status) ?? NovelStatus(rawValue: 0)
        self.tags = try c.decodeIfPresent([String].self, forKey: .tags) ?? []
        self.reads = try c.decodeIfPresent(Int.self, forKey: .reads) ?? 0
        self.coverUrl = try c.decodeIfPresent(String.self, forKey: .coverUrl) ?? ""
        self.coverExpiresAt = try c.decodeIfPresent(String.self, forKey: .coverExpiresAt) ?? ""
        self.showAtEpisode = try c.decodeIfPresent(Int.self, forKey: .showAtEpisode) ?? 0
    }
}

/// NovelComment 是小说书评/章评一条（ugc/novel_comment/{book,item}/v1/，
/// 2026-12-20 + 2026-12-23 匿名实测 code=0）。与短剧剧评
/// （SeriesReviews，commentapi 体系）是两套，勿混计数口径。
public struct NovelComment: Codable, Hashable, Sendable {
    public var id: String
    public var groupId: String
    public var bookId: String
    public var itemId: String
    public var text: String
    public var score: Double
    public var diggCount: Int
    public var replyCount: Int
    public var createTimestamp: Int
    public var userId: String
    public var userName: String
    public var userAvatar: String
    public var level: Int
    public var serviceId: Int
    public var replies: [NovelCommentReply]
    /// Images 是附图/表情包贴纸（条目顶层 image_data，另有平行的
    /// image_url/expand_image_url 数组，2026-12-25 样本实测）。
    public var images: [CommentImage]

    public init(id: String = "", groupId: String = "", bookId: String = "", itemId: String = "", text: String = "", score: Double = 0, diggCount: Int = 0, replyCount: Int = 0, createTimestamp: Int = 0, userId: String = "", userName: String = "", userAvatar: String = "", level: Int = 0, serviceId: Int = 0, replies: [NovelCommentReply] = [], images: [CommentImage] = []) {
        self.id = id
        self.groupId = groupId
        self.bookId = bookId
        self.itemId = itemId
        self.text = text
        self.score = score
        self.diggCount = diggCount
        self.replyCount = replyCount
        self.createTimestamp = createTimestamp
        self.userId = userId
        self.userName = userName
        self.userAvatar = userAvatar
        self.level = level
        self.serviceId = serviceId
        self.replies = replies
        self.images = images
    }

    enum CodingKeys: String, CodingKey {
        case id
        case groupId = "group_id"
        case bookId = "book_id"
        case itemId = "item_id"
        case text
        case score
        case diggCount = "digg_count"
        case replyCount = "reply_count"
        case createTimestamp = "create_timestamp"
        case userId = "user_id"
        case userName = "user_name"
        case userAvatar = "user_avatar"
        case level
        case serviceId = "service_id"
        case replies
        case images
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.id = try c.decodeIfPresent(String.self, forKey: .id) ?? ""
        self.groupId = try c.decodeIfPresent(String.self, forKey: .groupId) ?? ""
        self.bookId = try c.decodeIfPresent(String.self, forKey: .bookId) ?? ""
        self.itemId = try c.decodeIfPresent(String.self, forKey: .itemId) ?? ""
        self.text = try c.decodeIfPresent(String.self, forKey: .text) ?? ""
        self.score = try c.decodeIfPresent(Double.self, forKey: .score) ?? 0
        self.diggCount = try c.decodeIfPresent(Int.self, forKey: .diggCount) ?? 0
        self.replyCount = try c.decodeIfPresent(Int.self, forKey: .replyCount) ?? 0
        self.createTimestamp = try c.decodeIfPresent(Int.self, forKey: .createTimestamp) ?? 0
        self.userId = try c.decodeIfPresent(String.self, forKey: .userId) ?? ""
        self.userName = try c.decodeIfPresent(String.self, forKey: .userName) ?? ""
        self.userAvatar = try c.decodeIfPresent(String.self, forKey: .userAvatar) ?? ""
        self.level = try c.decodeIfPresent(Int.self, forKey: .level) ?? 0
        self.serviceId = try c.decodeIfPresent(Int.self, forKey: .serviceId) ?? 0
        self.replies = try c.decodeIfPresent([NovelCommentReply].self, forKey: .replies) ?? []
        self.images = try c.decodeIfPresent([CommentImage].self, forKey: .images) ?? []
    }
}

/// NovelCommentPage 是书评/章评一页。翻页把 NextOffset 填回
/// NovelCommentOptions.Offset；HasMore 为假即到底。ScoreCount /
/// Context 只在书评首页有（score_cnt 与平台原文案）。
public struct NovelCommentPage: Codable, Hashable, Sendable {
    public var items: [NovelComment]
    public var total: Int
    public var scoreCount: Int
    public var hasMore: Bool
    public var nextOffset: Int
    public var context: String

    public init(items: [NovelComment] = [], total: Int = 0, scoreCount: Int = 0, hasMore: Bool = false, nextOffset: Int = 0, context: String = "") {
        self.items = items
        self.total = total
        self.scoreCount = scoreCount
        self.hasMore = hasMore
        self.nextOffset = nextOffset
        self.context = context
    }

    enum CodingKeys: String, CodingKey {
        case items
        case total
        case scoreCount = "score_count"
        case hasMore = "has_more"
        case nextOffset = "next_offset"
        case context
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.items = try c.decodeIfPresent([NovelComment].self, forKey: .items) ?? []
        self.total = try c.decodeIfPresent(Int.self, forKey: .total) ?? 0
        self.scoreCount = try c.decodeIfPresent(Int.self, forKey: .scoreCount) ?? 0
        self.hasMore = try c.decodeIfPresent(Bool.self, forKey: .hasMore) ?? false
        self.nextOffset = try c.decodeIfPresent(Int.self, forKey: .nextOffset) ?? 0
        self.context = try c.decodeIfPresent(String.self, forKey: .context) ?? ""
    }
}

/// NovelCommentReply 是一条小说评论回复：书评条目内嵌预览
/// （detail_reply_list）、二级全量列表（NovelBookCommentReplies）与
/// 三级全量列表（NovelBookReplyReplies）共用同一形状，2026-12-25
/// 匿名实测。CreateTimestamp 是 Unix 秒，UI 据此做相对时间分档。
/// ReplyCount 是该条下挂的三级回复数（服务端字段 reply_cnt；三级
/// 条目恒 0——三级之间互回仍平铺在同一三级列表里，靠
/// ReplyToReplyID 指认被回的那条，服务端 level 恒为 2 不区分）。
/// ReplyToCommentID 二级时是父书评 id、三级时是锚定的二级 id；
/// ReplyToReplyID 为 "0"/空表示直接回锚点，非空是被回的具体回复
/// id（其作者名服务端不下发，调用方按 id 在同列表/锚点里查）。
/// SubReplies 是服务端随二级条目下发的三级预览（sub_reply，
/// 实测至多 10 条，顺序原样保留上游），全量走 NovelBookReplyReplies。
public struct NovelCommentReply: Codable, Hashable, Sendable {
    public var id: String
    public var text: String
    public var diggCount: Int
    public var replyCount: Int
    public var createTimestamp: Int
    public var userId: String
    public var userName: String
    public var userAvatar: String
    public var level: Int
    public var serviceId: Int
    public var replyToCommentId: String
    public var replyToReplyId: String
    public var subReplies: [NovelCommentReply]
    /// Images 是附图/表情包贴纸（条目顶层 image_data/image_url），
    /// 纯贴纸回复 Text 为空、只有这一项。
    public var images: [CommentImage]

    public init(id: String = "", text: String = "", diggCount: Int = 0, replyCount: Int = 0, createTimestamp: Int = 0, userId: String = "", userName: String = "", userAvatar: String = "", level: Int = 0, serviceId: Int = 0, replyToCommentId: String = "", replyToReplyId: String = "", subReplies: [NovelCommentReply] = [], images: [CommentImage] = []) {
        self.id = id
        self.text = text
        self.diggCount = diggCount
        self.replyCount = replyCount
        self.createTimestamp = createTimestamp
        self.userId = userId
        self.userName = userName
        self.userAvatar = userAvatar
        self.level = level
        self.serviceId = serviceId
        self.replyToCommentId = replyToCommentId
        self.replyToReplyId = replyToReplyId
        self.subReplies = subReplies
        self.images = images
    }

    enum CodingKeys: String, CodingKey {
        case id
        case text
        case diggCount = "digg_count"
        case replyCount = "reply_count"
        case createTimestamp = "create_timestamp"
        case userId = "user_id"
        case userName = "user_name"
        case userAvatar = "user_avatar"
        case level
        case serviceId = "service_id"
        case replyToCommentId = "reply_to_comment_id"
        case replyToReplyId = "reply_to_reply_id"
        case subReplies = "sub_replies"
        case images
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.id = try c.decodeIfPresent(String.self, forKey: .id) ?? ""
        self.text = try c.decodeIfPresent(String.self, forKey: .text) ?? ""
        self.diggCount = try c.decodeIfPresent(Int.self, forKey: .diggCount) ?? 0
        self.replyCount = try c.decodeIfPresent(Int.self, forKey: .replyCount) ?? 0
        self.createTimestamp = try c.decodeIfPresent(Int.self, forKey: .createTimestamp) ?? 0
        self.userId = try c.decodeIfPresent(String.self, forKey: .userId) ?? ""
        self.userName = try c.decodeIfPresent(String.self, forKey: .userName) ?? ""
        self.userAvatar = try c.decodeIfPresent(String.self, forKey: .userAvatar) ?? ""
        self.level = try c.decodeIfPresent(Int.self, forKey: .level) ?? 0
        self.serviceId = try c.decodeIfPresent(Int.self, forKey: .serviceId) ?? 0
        self.replyToCommentId = try c.decodeIfPresent(String.self, forKey: .replyToCommentId) ?? ""
        self.replyToReplyId = try c.decodeIfPresent(String.self, forKey: .replyToReplyId) ?? ""
        self.subReplies = try c.decodeIfPresent([NovelCommentReply].self, forKey: .subReplies) ?? []
        self.images = try c.decodeIfPresent([CommentImage].self, forKey: .images) ?? []
    }
}

/// NovelReplyPage 是二级/三级回复全量列表的一页。翻页把
/// NextOffset 填回 NovelCommentReplyOptions.Offset；HasMore 为假即
/// 到底。Total 是该层总数（二级=data.reply_count，三级=
/// data.count），与父条目 ReplyCount 同口径。Items 顺序原样
/// 保留上游（二级热度序分页、三级服务端时间正序分页），解析层
/// 不重排；跨页拼全量按返回先后拼接、只按 id 去重保留首次
/// 位置。注意逐页反转≠全局倒序：每页单独反转再拼接会在页
/// 边界形成分块倒挂；全局反转上游序也不等于时间正序（热度
/// 混排），两者都不做。
public struct NovelReplyPage: Codable, Hashable, Sendable {
    public var items: [NovelCommentReply]
    public var total: Int
    public var hasMore: Bool
    public var nextOffset: Int

    public init(items: [NovelCommentReply] = [], total: Int = 0, hasMore: Bool = false, nextOffset: Int = 0) {
        self.items = items
        self.total = total
        self.hasMore = hasMore
        self.nextOffset = nextOffset
    }

    enum CodingKeys: String, CodingKey {
        case items
        case total
        case hasMore = "has_more"
        case nextOffset = "next_offset"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.items = try c.decodeIfPresent([NovelCommentReply].self, forKey: .items) ?? []
        self.total = try c.decodeIfPresent(Int.self, forKey: .total) ?? 0
        self.hasMore = try c.decodeIfPresent(Bool.self, forKey: .hasMore) ?? false
        self.nextOffset = try c.decodeIfPresent(Int.self, forKey: .nextOffset) ?? 0
    }
}

/// NovelStatus 是客户端的 NovelCreationStatus；未给出时为 -1。
public struct NovelStatus: RawRepresentable, Codable, Hashable, Sendable {
    public var rawValue: Int

    public init(rawValue: Int) {
        self.rawValue = rawValue
    }

    /// 已完结
    public static let finished = NovelStatus(rawValue: 0)
    /// 连载中
    public static let ongoing = NovelStatus(rawValue: 1)
    /// 今日更新
    public static let updatedToday = NovelStatus(rawValue: 3)
}

/// PayType 是 pay_info.pay_type，取自 com.dragon.read.rpc.model.VideoPayType。
public struct PayType: RawRepresentable, Codable, Hashable, Sendable {
    public var rawValue: Int

    public init(rawValue: Int) {
        self.rawValue = rawValue
    }

    /// PayFree 表示无需账号即可观看。
    public static let free = PayType(rawValue: 0)
    /// PayVip 表示需要订阅。
    public static let vip = PayType(rawValue: 1)
    /// PaySingle 表示需要单次购买。
    public static let single = PayType(rawValue: 2)
}

/// Person 是演员或角色的主页。
public struct Person: Codable, Hashable, Sendable {
    public var userId: String
    public var name: String
    public var description: String
    public var avatarUrl: String
    /// Tags 是主页上的头衔（"女演员"、"虚拟人物"）；
    /// Labels 是名字下方的小徽标（"水瓶座"）。
    public var tags: [String]
    public var labels: [String]
    /// Followers 是粉丝数；Likes 是获赞数。
    public var followers: Int
    public var likes: Int

    public init(userId: String = "", name: String = "", description: String = "", avatarUrl: String = "", tags: [String] = [], labels: [String] = [], followers: Int = 0, likes: Int = 0) {
        self.userId = userId
        self.name = name
        self.description = description
        self.avatarUrl = avatarUrl
        self.tags = tags
        self.labels = labels
        self.followers = followers
        self.likes = likes
    }

    enum CodingKeys: String, CodingKey {
        case userId = "user_id"
        case name
        case description
        case avatarUrl = "avatar_url"
        case tags
        case labels
        case followers
        case likes
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.userId = try c.decodeIfPresent(String.self, forKey: .userId) ?? ""
        self.name = try c.decodeIfPresent(String.self, forKey: .name) ?? ""
        self.description = try c.decodeIfPresent(String.self, forKey: .description) ?? ""
        self.avatarUrl = try c.decodeIfPresent(String.self, forKey: .avatarUrl) ?? ""
        self.tags = try c.decodeIfPresent([String].self, forKey: .tags) ?? []
        self.labels = try c.decodeIfPresent([String].self, forKey: .labels) ?? []
        self.followers = try c.decodeIfPresent(Int.self, forKey: .followers) ?? 0
        self.likes = try c.decodeIfPresent(Int.self, forKey: .likes) ?? 0
    }
}

/// PlatformType 是 video_platform，
/// 取自 com.dragon.read.rpc.model.VideoPlatformType。
public struct PlatformType: RawRepresentable, Codable, Hashable, Sendable {
    public var rawValue: Int

    public init(rawValue: Int) {
        self.rawValue = rawValue
    }

    /// 未知；有声书带此值
    public static let unknown = PlatformType(rawValue: 0)
    /// 抖音
    public static let douyin = PlatformType(rawValue: 1)
    /// UGC 视频
    public static let ugcVideo = PlatformType(rawValue: 2)
    /// 站外与自制短剧
    public static let outer = PlatformType(rawValue: 3)
    /// 西瓜视频，电影来自这里
    public static let xigua = PlatformType(rawValue: 4)
    /// Chameleon
    public static let chameleon = PlatformType(rawValue: 5)
    /// 混合来源
    public static let mixed = PlatformType(rawValue: 1024)
}

/// Playback 是一个已解析的匿名媒体模型。它描述服务端提供的内容，
/// 从不携带解密密钥或许可证材料。
public struct Playback: Codable, Hashable, Sendable {
    public var episodeId: String
    /// VideoID 是分集背后的媒体 id。
    public var videoId: String
    /// MediaType 是服务端的媒体类型，例如 "video"。
    public var mediaType: String
    public var durationSeconds: Int
    /// ExpiresAt 是流 URL 失效的时间，单位是 unix 秒。
    public var expiresAt: Int
    /// Protected 标记加密的分集；参见 Stream.Protected。
    public var protected: Bool
    public var streams: [Stream]
    /// AudioURL 是分段（DASH）作品（如长片电影）的独立音轨。
    /// 单文件的表示形式留空。
    public var audioUrl: String

    public init(episodeId: String = "", videoId: String = "", mediaType: String = "", durationSeconds: Int = 0, expiresAt: Int = 0, protected: Bool = false, streams: [Stream] = [], audioUrl: String = "") {
        self.episodeId = episodeId
        self.videoId = videoId
        self.mediaType = mediaType
        self.durationSeconds = durationSeconds
        self.expiresAt = expiresAt
        self.protected = protected
        self.streams = streams
        self.audioUrl = audioUrl
    }

    enum CodingKeys: String, CodingKey {
        case episodeId = "episode_id"
        case videoId = "video_id"
        case mediaType = "media_type"
        case durationSeconds = "duration_seconds"
        case expiresAt = "expires_at"
        case protected
        case streams
        case audioUrl = "audio_url"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.episodeId = try c.decodeIfPresent(String.self, forKey: .episodeId) ?? ""
        self.videoId = try c.decodeIfPresent(String.self, forKey: .videoId) ?? ""
        self.mediaType = try c.decodeIfPresent(String.self, forKey: .mediaType) ?? ""
        self.durationSeconds = try c.decodeIfPresent(Int.self, forKey: .durationSeconds) ?? 0
        self.expiresAt = try c.decodeIfPresent(Int.self, forKey: .expiresAt) ?? 0
        self.protected = try c.decodeIfPresent(Bool.self, forKey: .protected) ?? false
        self.streams = try c.decodeIfPresent([Stream].self, forKey: .streams) ?? []
        self.audioUrl = try c.decodeIfPresent(String.self, forKey: .audioUrl) ?? ""
    }
}

/// RankBoard 是某个榜单内容下的一个榜（推荐榜、热播榜……）。
public struct RankBoard: Codable, Hashable, Sendable {
    public var id: String
    public var name: String
    public var selected: Bool

    public init(id: String = "", name: String = "", selected: Bool = false) {
        self.id = id
        self.name = name
        self.selected = selected
    }

    enum CodingKeys: String, CodingKey {
        case id
        case name
        case selected
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.id = try c.decodeIfPresent(String.self, forKey: .id) ?? ""
        self.name = try c.decodeIfPresent(String.self, forKey: .name) ?? ""
        self.selected = try c.decodeIfPresent(Bool.self, forKey: .selected) ?? false
    }
}

/// RankChange 是榜单行的变动（客户端中的 RankChangeType）。
public struct RankChange: Codable, Hashable, Sendable {
    public var kind: RankChangeKind
    /// Places 是该行变动的位数；新上榜或不变的行为 0。
    public var places: Int

    public init(kind: RankChangeKind = RankChangeKind(rawValue: 0), places: Int = 0) {
        self.kind = kind
        self.places = places
    }

    enum CodingKeys: String, CodingKey {
        case kind
        case places
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.kind = try c.decodeIfPresent(RankChangeKind.self, forKey: .kind) ?? RankChangeKind(rawValue: 0)
        self.places = try c.decodeIfPresent(Int.self, forKey: .places) ?? 0
    }
}

/// RankChangeKind 的取值即客户端的 RankChangeType。
public struct RankChangeKind: RawRepresentable, Codable, Hashable, Sendable {
    public var rawValue: Int

    public init(rawValue: Int) {
        self.rawValue = rawValue
    }

    /// 新上榜
    public static let new = RankChangeKind(rawValue: 0)
    /// 上升 RankChange.Places 位
    public static let up = RankChangeKind(rawValue: 1)
    /// 下降 RankChange.Places 位
    public static let down = RankChangeKind(rawValue: 2)
    /// 名次不变
    public static let unchanged = RankChangeKind(rawValue: 3)
}

/// RankContent 是短剧榜单页的一个内容
/// （全部、真人剧、漫剧、AI剧、系列剧、演员），带有自己的各个榜。
public struct RankContent: Codable, Hashable, Sendable {
    public var id: String
    public var name: String
    public var selected: Bool
    public var boards: [RankBoard]

    public init(id: String = "", name: String = "", selected: Bool = false, boards: [RankBoard] = []) {
        self.id = id
        self.name = name
        self.selected = selected
        self.boards = boards
    }

    enum CodingKeys: String, CodingKey {
        case id
        case name
        case selected
        case boards
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.id = try c.decodeIfPresent(String.self, forKey: .id) ?? ""
        self.name = try c.decodeIfPresent(String.self, forKey: .name) ?? ""
        self.selected = try c.decodeIfPresent(Bool.self, forKey: .selected) ?? false
        self.boards = try c.decodeIfPresent([RankBoard].self, forKey: .boards) ?? []
    }
}

/// RankItem 是榜单的一行。
public struct RankItem: Codable, Hashable, Sendable {
    /// Rank 是服务端给该行的名次（参见 Position）。
    public var rank: Int
    /// Votes 和 Kind 用于活动榜单行：分别是票数和服务端的条目类型，原样透传。
    public var votes: Int
    public var kind: Int
    /// Actor 在书籍榜单上是作者，在活动榜单或短剧演员榜上是演员名。
    public var actor: String
    public var seriesId: String
    public var title: String
    public var coverUrl: String
    /// Score 是显示的热度（"2550万热度"、"998万推荐"、"平台推荐"）。
    public var score: String
    /// EpisodeCount 由短剧榜单填充。
    public var episodeCount: Int
    /// Position 是该行在短剧榜单页上的名次，从 1 开始。Rank 是服务端自己的编号，
    /// 在推广行前后会重复，在推荐榜上是个性化的。
    public var position: Int
    /// Promoted 标记服务端插入短剧榜单的行：它显示 "平台推荐" 而非热度，
    /// 名次照抄下一行（实测）。
    public var promoted: Bool
    /// ActorID、AvatarURL、Intro 和 Details 用于短剧榜单的演员行，
    /// 该行的 Actor 是名字，Score 是人气。Intro 列出作品；
    /// Details 存放 "67部作品" 这样的行。
    public var actorId: String
    /// UserID 是演员的账号，即 ActorProfile 和 ActorWorks 接受的 id。
    public var userId: String
    public var avatarUrl: String
    public var intro: String
    public var details: [String]
    /// Change 是该行相对上一期榜单的变动（如果有）。
    public var change: RankChange?
    /// Description 是简介（video_desc），短剧榜单行可用时填充。
    public var description: String
    /// Rating 是评分原文（如 "8.4"），来自 video_data.score。
    public var rating: String
    /// HeatText 是热度文案（如 "4386万热度"），来自 secondary_info_list。
    public var heatText: String
    /// Category 是主分类名（如 "剧情"），来自 sub_title_list 中 data_type=3 的项。
    public var category: String
    /// Actors 是主演名（sub_title_list 中 data_type=23 的项，多个以 " / " 连接）。
    public var actors: String
    /// TagText 是角标文案（如 "新剧"），来自 tag_info.text。
    public var tagText: String

    public init(rank: Int = 0, votes: Int = 0, kind: Int = 0, actor: String = "", seriesId: String = "", title: String = "", coverUrl: String = "", score: String = "", episodeCount: Int = 0, position: Int = 0, promoted: Bool = false, actorId: String = "", userId: String = "", avatarUrl: String = "", intro: String = "", details: [String] = [], change: RankChange? = nil, description: String = "", rating: String = "", heatText: String = "", category: String = "", actors: String = "", tagText: String = "") {
        self.rank = rank
        self.votes = votes
        self.kind = kind
        self.actor = actor
        self.seriesId = seriesId
        self.title = title
        self.coverUrl = coverUrl
        self.score = score
        self.episodeCount = episodeCount
        self.position = position
        self.promoted = promoted
        self.actorId = actorId
        self.userId = userId
        self.avatarUrl = avatarUrl
        self.intro = intro
        self.details = details
        self.change = change
        self.description = description
        self.rating = rating
        self.heatText = heatText
        self.category = category
        self.actors = actors
        self.tagText = tagText
    }

    enum CodingKeys: String, CodingKey {
        case rank
        case votes
        case kind
        case actor
        case seriesId = "series_id"
        case title
        case coverUrl = "cover_url"
        case score
        case episodeCount = "episode_count"
        case position
        case promoted
        case actorId = "actor_id"
        case userId = "user_id"
        case avatarUrl = "avatar_url"
        case intro
        case details
        case change
        case description
        case rating
        case heatText = "heat_text"
        case category
        case actors
        case tagText = "tag_text"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.rank = try c.decodeIfPresent(Int.self, forKey: .rank) ?? 0
        self.votes = try c.decodeIfPresent(Int.self, forKey: .votes) ?? 0
        self.kind = try c.decodeIfPresent(Int.self, forKey: .kind) ?? 0
        self.actor = try c.decodeIfPresent(String.self, forKey: .actor) ?? ""
        self.seriesId = try c.decodeIfPresent(String.self, forKey: .seriesId) ?? ""
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.coverUrl = try c.decodeIfPresent(String.self, forKey: .coverUrl) ?? ""
        self.score = try c.decodeIfPresent(String.self, forKey: .score) ?? ""
        self.episodeCount = try c.decodeIfPresent(Int.self, forKey: .episodeCount) ?? 0
        self.position = try c.decodeIfPresent(Int.self, forKey: .position) ?? 0
        self.promoted = try c.decodeIfPresent(Bool.self, forKey: .promoted) ?? false
        self.actorId = try c.decodeIfPresent(String.self, forKey: .actorId) ?? ""
        self.userId = try c.decodeIfPresent(String.self, forKey: .userId) ?? ""
        self.avatarUrl = try c.decodeIfPresent(String.self, forKey: .avatarUrl) ?? ""
        self.intro = try c.decodeIfPresent(String.self, forKey: .intro) ?? ""
        self.details = try c.decodeIfPresent([String].self, forKey: .details) ?? []
        self.change = try c.decodeIfPresent(RankChange.self, forKey: .change)
        self.description = try c.decodeIfPresent(String.self, forKey: .description) ?? ""
        self.rating = try c.decodeIfPresent(String.self, forKey: .rating) ?? ""
        self.heatText = try c.decodeIfPresent(String.self, forKey: .heatText) ?? ""
        self.category = try c.decodeIfPresent(String.self, forKey: .category) ?? ""
        self.actors = try c.decodeIfPresent(String.self, forKey: .actors) ?? ""
        self.tagText = try c.decodeIfPresent(String.self, forKey: .tagText) ?? ""
    }
}

/// RankList 是活动的一个榜单频道。
public struct RankList: Codable, Hashable, Sendable {
    public var id: String
    public var name: String
    /// Type 和 Size 是服务端的榜单类型和长度，原样透传。
    public var type: Int
    public var size: Int

    public init(id: String = "", name: String = "", type: Int = 0, size: Int = 0) {
        self.id = id
        self.name = name
        self.type = type
        self.size = size
    }

    enum CodingKeys: String, CodingKey {
        case id
        case name
        case type
        case size
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.id = try c.decodeIfPresent(String.self, forKey: .id) ?? ""
        self.name = try c.decodeIfPresent(String.self, forKey: .name) ?? ""
        self.type = try c.decodeIfPresent(Int.self, forKey: .type) ?? 0
        self.size = try c.decodeIfPresent(Int.self, forKey: .size) ?? 0
    }
}

/// Ranking 是一个活动榜单页。
public struct Ranking: Codable, Hashable, Sendable {
    public var listName: String
    /// Lists 是该活动的其他榜单频道。
    public var lists: [RankList]
    public var items: [RankItem]
    public var hasMore: Bool
    /// NextOffset 用于续取列表（RankRows 把它当作 offset）；
    /// SessionID 是服务端上报的分页会话。
    public var nextOffset: Int
    /// ActivityStage 和 CanVote 是服务端上报的活动状态。
    public var activityStage: Int
    public var canVote: Bool
    public var sessionId: String

    public init(listName: String = "", lists: [RankList] = [], items: [RankItem] = [], hasMore: Bool = false, nextOffset: Int = 0, activityStage: Int = 0, canVote: Bool = false, sessionId: String = "") {
        self.listName = listName
        self.lists = lists
        self.items = items
        self.hasMore = hasMore
        self.nextOffset = nextOffset
        self.activityStage = activityStage
        self.canVote = canVote
        self.sessionId = sessionId
    }

    enum CodingKeys: String, CodingKey {
        case listName = "list_name"
        case lists
        case items
        case hasMore = "has_more"
        case nextOffset = "next_offset"
        case activityStage = "activity_stage"
        case canVote = "can_vote"
        case sessionId = "session_id"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.listName = try c.decodeIfPresent(String.self, forKey: .listName) ?? ""
        self.lists = try c.decodeIfPresent([RankList].self, forKey: .lists) ?? []
        self.items = try c.decodeIfPresent([RankItem].self, forKey: .items) ?? []
        self.hasMore = try c.decodeIfPresent(Bool.self, forKey: .hasMore) ?? false
        self.nextOffset = try c.decodeIfPresent(Int.self, forKey: .nextOffset) ?? 0
        self.activityStage = try c.decodeIfPresent(Int.self, forKey: .activityStage) ?? 0
        self.canVote = try c.decodeIfPresent(Bool.self, forKey: .canVote) ?? false
        self.sessionId = try c.decodeIfPresent(String.self, forKey: .sessionId) ?? ""
    }
}

/// Recommend 是一部短剧的相关视频单元：包含各行、单元标题，
/// 以及客户端为后续请求保留的分页会话。
public struct Recommend: Codable, Hashable, Sendable {
    public var cellTitle: String
    public var sessionId: String
    public var items: [SeriesSummary]

    public init(cellTitle: String = "", sessionId: String = "", items: [SeriesSummary] = []) {
        self.cellTitle = cellTitle
        self.sessionId = sessionId
        self.items = items
    }

    enum CodingKeys: String, CodingKey {
        case cellTitle = "cell_title"
        case sessionId = "session_id"
        case items
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.cellTitle = try c.decodeIfPresent(String.self, forKey: .cellTitle) ?? ""
        self.sessionId = try c.decodeIfPresent(String.self, forKey: .sessionId) ?? ""
        self.items = try c.decodeIfPresent([SeriesSummary].self, forKey: .items) ?? []
    }
}

/// RelatedVideo 是小说关联的一部改编短剧（related_video 的
/// related_video_version_list 一条）：VideoVersionID 是短剧侧的
/// series_id，可直接进短剧详情；SubTitle 是副标题行（如集数/
/// 播放量文案），服务端给出时才有。
public struct RelatedVideo: Codable, Hashable, Sendable {
    public var videoVersionId: String
    public var title: String
    public var cover: String
    public var subTitle: String

    public init(videoVersionId: String = "", title: String = "", cover: String = "", subTitle: String = "") {
        self.videoVersionId = videoVersionId
        self.title = title
        self.cover = cover
        self.subTitle = subTitle
    }

    enum CodingKeys: String, CodingKey {
        case videoVersionId = "video_version_id"
        case title
        case cover
        case subTitle = "sub_title"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.videoVersionId = try c.decodeIfPresent(String.self, forKey: .videoVersionId) ?? ""
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.cover = try c.decodeIfPresent(String.self, forKey: .cover) ?? ""
        self.subTitle = try c.decodeIfPresent(String.self, forKey: .subTitle) ?? ""
    }
}

/// RelatedWork 是 plan 接口 show_type=547 格里的一部相关作品：
/// SeriesID 可直接进短剧详情；TagText 是服务端原样下发的角标
/// 文案（tag_info.text：家族季为「第N季」，跨改编为「同IP」）；
/// Upcoming 为真表示预约壳——集数为 0（episode_cnt=0，如废土
/// 第四季），此时副标题不写「共0集」，改写「即将上线」。
public struct RelatedWork: Codable, Hashable, Sendable {
    public var seriesId: String
    public var title: String
    public var cover: String
    public var episodeCount: Int
    public var score: String
    public var seasonIndex: Int
    public var tagText: String
    public var vertical: Bool
    public var upcoming: Bool
    /// SeasonCount 是同 IP 该部剧相关行显示的季数：已上线季的
    /// 行数，取系列剧行（Seasons，与详情页选季同一份数据）逐行
    /// 判已上线后得出，待上线/预约季不计（用户 2026-12-08 定）；
    /// 季表缺号也按实际行数算（如聚宝仙盆无 S7 行、已上线
    /// 15 行，显示 15）。不是本次 plan 返回里数出来的条数——
    /// plan 每次只抽一部分季回来。全未上线时为 0，调用方据此
    /// 不显示季数。
    public var seasonCount: Int

    public init(seriesId: String = "", title: String = "", cover: String = "", episodeCount: Int = 0, score: String = "", seasonIndex: Int = 0, tagText: String = "", vertical: Bool = false, upcoming: Bool = false, seasonCount: Int = 0) {
        self.seriesId = seriesId
        self.title = title
        self.cover = cover
        self.episodeCount = episodeCount
        self.score = score
        self.seasonIndex = seasonIndex
        self.tagText = tagText
        self.vertical = vertical
        self.upcoming = upcoming
        self.seasonCount = seasonCount
    }

    enum CodingKeys: String, CodingKey {
        case seriesId = "series_id"
        case title
        case cover
        case episodeCount = "episode_count"
        case score
        case seasonIndex = "season_index"
        case tagText = "tag_text"
        case vertical
        case upcoming
        case seasonCount = "season_count"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.seriesId = try c.decodeIfPresent(String.self, forKey: .seriesId) ?? ""
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.cover = try c.decodeIfPresent(String.self, forKey: .cover) ?? ""
        self.episodeCount = try c.decodeIfPresent(Int.self, forKey: .episodeCount) ?? 0
        self.score = try c.decodeIfPresent(String.self, forKey: .score) ?? ""
        self.seasonIndex = try c.decodeIfPresent(Int.self, forKey: .seasonIndex) ?? 0
        self.tagText = try c.decodeIfPresent(String.self, forKey: .tagText) ?? ""
        self.vertical = try c.decodeIfPresent(Bool.self, forKey: .vertical) ?? false
        self.upcoming = try c.decodeIfPresent(Bool.self, forKey: .upcoming) ?? false
        self.seasonCount = try c.decodeIfPresent(Int.self, forKey: .seasonCount) ?? 0
    }
}

/// ReviewAiItem 是 AI 剧评总结的一个维度（extra.ai_summary.items）。
public struct ReviewAiItem: Codable, Hashable, Sendable {
    public var dimension: String
    public var text: String

    public init(dimension: String = "", text: String = "") {
        self.dimension = dimension
        self.text = text
    }

    enum CodingKeys: String, CodingKey {
        case dimension
        case text
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.dimension = try c.decodeIfPresent(String.self, forKey: .dimension) ?? ""
        self.text = try c.decodeIfPresent(String.self, forKey: .text) ?? ""
    }
}

/// ReviewFilterTag 是剧评页顶部的筛选标签（extra.filter_tag）：
/// 点选后以 TagID 重新请求列表（business_param.tag_id）。
public struct ReviewFilterTag: Codable, Hashable, Sendable {
    public var id: String
    public var name: String
    public var count: Int

    public init(id: String = "", name: String = "", count: Int = 0) {
        self.id = id
        self.name = name
        self.count = count
    }

    enum CodingKeys: String, CodingKey {
        case id
        case name
        case count
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.id = try c.decodeIfPresent(String.self, forKey: .id) ?? ""
        self.name = try c.decodeIfPresent(String.self, forKey: .name) ?? ""
        self.count = try c.decodeIfPresent(Int.self, forKey: .count) ?? 0
    }
}

/// Season 是合集（多季合集）中的一项。
public struct Season: Codable, Hashable, Sendable {
    public var seriesId: String
    public var title: String
    /// Index 是季序号，从 1 开始。
    public var index: Int
    public var coverUrl: String
    public var episodeCount: Int
    public var status: SeriesStatus
    /// OnlineText 是平台给未上线季的上线文案（如 "预计12月19日上线"），
    /// 来自系列行 sub_title_list；已上线季为空。
    public var onlineText: String
    /// ReserveText 是未上线季的预约文案（如 "12.2万人预约"）。
    public var reserveText: String

    public init(seriesId: String = "", title: String = "", index: Int = 0, coverUrl: String = "", episodeCount: Int = 0, status: SeriesStatus = SeriesStatus(rawValue: 0), onlineText: String = "", reserveText: String = "") {
        self.seriesId = seriesId
        self.title = title
        self.index = index
        self.coverUrl = coverUrl
        self.episodeCount = episodeCount
        self.status = status
        self.onlineText = onlineText
        self.reserveText = reserveText
    }

    enum CodingKeys: String, CodingKey {
        case seriesId = "series_id"
        case title
        case index
        case coverUrl = "cover_url"
        case episodeCount = "episode_count"
        case status
        case onlineText = "online_text"
        case reserveText = "reserve_text"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.seriesId = try c.decodeIfPresent(String.self, forKey: .seriesId) ?? ""
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.index = try c.decodeIfPresent(Int.self, forKey: .index) ?? 0
        self.coverUrl = try c.decodeIfPresent(String.self, forKey: .coverUrl) ?? ""
        self.episodeCount = try c.decodeIfPresent(Int.self, forKey: .episodeCount) ?? 0
        self.status = try c.decodeIfPresent(SeriesStatus.self, forKey: .status) ?? SeriesStatus(rawValue: 0)
        self.onlineText = try c.decodeIfPresent(String.self, forKey: .onlineText) ?? ""
        self.reserveText = try c.decodeIfPresent(String.self, forKey: .reserveText) ?? ""
    }
}

/// Series 是一部短剧的详情视图。
public struct Series: Codable, Hashable, Sendable {
    public var id: String
    public var title: String
    public var description: String
    public var coverUrl: String
    /// CoverExpiresAt 是 CoverURL 的签名过期时间（x-expires）；
    /// 过期后要从 API 重新获取封面。
    public var coverExpiresAt: String
    public var episodeCount: Int
    /// Author、Category 和 Words 由分类页的行填充。
    public var author: String
    public var category: String
    public var words: Int
    /// HeatText 是服务端给的热度文案（如 "5418万热度"），来自推荐理由/次要信息行。
    public var heatText: String
    /// Rating 是评分原文（如 "8.4"），只有部分列表面（搜索/榜单）提供。
    public var rating: String
    /// Tags 是分类名以 "·" 连接的标签串（如 "剧情·重生·逆袭"）。
    public var tags: String
    /// PlayCount 是播放量（series_play_cnt / play_cnt），可用时填充。
    /// JSON 名用 list_play_count，避免与 Series.PlayCount（play_count）冲突。
    public var listPlayCount: Int
    /// PlatformCode 是 video_platform（0=书籍/有声书，其余为视频平台），列表面可用时填充。
    /// JSON 名用 platform_code，避免与 Series.Platform（同名 platform）冲突。
    public var platformCode: Int
    /// TotalPrice 是书籍的整本币价（total_price），>0 表示该书参与金币付费；
    /// 0 表示免费。只在书籍列表面（分类落地页）填充。
    public var totalPrice: Int
    /// AudioBookIDs 是该小说关联的真人有声书 book_id 列表
    /// （related_audio_bookids），只在书籍列表面填充。
    public var audioBookIds: [String]
    /// Status 是发布状态；PayType 是付费墙状态。
    public var status: SeriesStatus
    public var payType: PayType
    /// ContentType 和 Platform 描述作品是什么、来自哪里（短剧、电影、漫剧……）。
    public var contentType: ContentType
    public var platform: PlatformType
    /// Heat 是原始热度分；App 将其显示为 "红果热度值N万"。
    public var heat: Int
    /// PlayCount 是短剧的总播放量（series_play_cnt）。
    public var playCount: Int
    /// FollowCount 和 DiggCount 是标题旁显示的计数。
    public var followCount: Int
    public var diggCount: Int
    /// CreatedAt 是发布时间（create_time，unix 秒）。
    public var createdAt: String
    /// RightText 是集数旁的角标（"更新至12集"）。
    public var rightText: String
    /// Subtitles 是标题下方的简短状态行。
    public var subtitles: [String]
    /// AgeGate 对不受限的作品为 0。
    public var ageGate: Int
    /// IsMultiSeason 标记属于多季合集的作品。
    public var isMultiSeason: Bool
    /// SeasonIndex 是该合集内的季序号，从 1 开始。
    public var seasonIndex: Int
    /// RelatedAlbumID 是各季共用的合集 id。
    public var relatedAlbumId: String
    /// RelatedNovelBookID 是短剧改编的小说（如已公开）。
    public var relatedNovelBookId: String
    /// Novel 是详情页链接的原著小说（video_relate_book），服务端给出时才有。
    public var novel: Novel?
    /// Rows 是详情页的次要信息行（季、分类、演员）。
    public var rows: [InfoRow]

    public init(id: String = "", title: String = "", description: String = "", coverUrl: String = "", coverExpiresAt: String = "", episodeCount: Int = 0, author: String = "", category: String = "", words: Int = 0, heatText: String = "", rating: String = "", tags: String = "", listPlayCount: Int = 0, platformCode: Int = 0, totalPrice: Int = 0, audioBookIds: [String] = [], status: SeriesStatus = SeriesStatus(rawValue: 0), payType: PayType = PayType(rawValue: 0), contentType: ContentType = ContentType(rawValue: 0), platform: PlatformType = PlatformType(rawValue: 0), heat: Int = 0, playCount: Int = 0, followCount: Int = 0, diggCount: Int = 0, createdAt: String = "", rightText: String = "", subtitles: [String] = [], ageGate: Int = 0, isMultiSeason: Bool = false, seasonIndex: Int = 0, relatedAlbumId: String = "", relatedNovelBookId: String = "", novel: Novel? = nil, rows: [InfoRow] = []) {
        self.id = id
        self.title = title
        self.description = description
        self.coverUrl = coverUrl
        self.coverExpiresAt = coverExpiresAt
        self.episodeCount = episodeCount
        self.author = author
        self.category = category
        self.words = words
        self.heatText = heatText
        self.rating = rating
        self.tags = tags
        self.listPlayCount = listPlayCount
        self.platformCode = platformCode
        self.totalPrice = totalPrice
        self.audioBookIds = audioBookIds
        self.status = status
        self.payType = payType
        self.contentType = contentType
        self.platform = platform
        self.heat = heat
        self.playCount = playCount
        self.followCount = followCount
        self.diggCount = diggCount
        self.createdAt = createdAt
        self.rightText = rightText
        self.subtitles = subtitles
        self.ageGate = ageGate
        self.isMultiSeason = isMultiSeason
        self.seasonIndex = seasonIndex
        self.relatedAlbumId = relatedAlbumId
        self.relatedNovelBookId = relatedNovelBookId
        self.novel = novel
        self.rows = rows
    }

    enum CodingKeys: String, CodingKey {
        case id
        case title
        case description
        case coverUrl = "cover_url"
        case coverExpiresAt = "cover_expires_at"
        case episodeCount = "episode_count"
        case author
        case category
        case words
        case heatText = "heat_text"
        case rating
        case tags
        case listPlayCount = "list_play_count"
        case platformCode = "platform_code"
        case totalPrice = "total_price"
        case audioBookIds = "audio_book_ids"
        case status
        case payType = "pay_type"
        case contentType = "content_type"
        case platform
        case heat
        case playCount = "play_count"
        case followCount = "follow_count"
        case diggCount = "digg_count"
        case createdAt = "created_at"
        case rightText = "right_text"
        case subtitles
        case ageGate = "age_gate"
        case isMultiSeason = "is_multi_season"
        case seasonIndex = "season_index"
        case relatedAlbumId = "related_album_id"
        case relatedNovelBookId = "related_novel_book_id"
        case novel
        case rows
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.id = try c.decodeIfPresent(String.self, forKey: .id) ?? ""
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.description = try c.decodeIfPresent(String.self, forKey: .description) ?? ""
        self.coverUrl = try c.decodeIfPresent(String.self, forKey: .coverUrl) ?? ""
        self.coverExpiresAt = try c.decodeIfPresent(String.self, forKey: .coverExpiresAt) ?? ""
        self.episodeCount = try c.decodeIfPresent(Int.self, forKey: .episodeCount) ?? 0
        self.author = try c.decodeIfPresent(String.self, forKey: .author) ?? ""
        self.category = try c.decodeIfPresent(String.self, forKey: .category) ?? ""
        self.words = try c.decodeIfPresent(Int.self, forKey: .words) ?? 0
        self.heatText = try c.decodeIfPresent(String.self, forKey: .heatText) ?? ""
        self.rating = try c.decodeIfPresent(String.self, forKey: .rating) ?? ""
        self.tags = try c.decodeIfPresent(String.self, forKey: .tags) ?? ""
        self.listPlayCount = try c.decodeIfPresent(Int.self, forKey: .listPlayCount) ?? 0
        self.platformCode = try c.decodeIfPresent(Int.self, forKey: .platformCode) ?? 0
        self.totalPrice = try c.decodeIfPresent(Int.self, forKey: .totalPrice) ?? 0
        self.audioBookIds = try c.decodeIfPresent([String].self, forKey: .audioBookIds) ?? []
        self.status = try c.decodeIfPresent(SeriesStatus.self, forKey: .status) ?? SeriesStatus(rawValue: 0)
        self.payType = try c.decodeIfPresent(PayType.self, forKey: .payType) ?? PayType(rawValue: 0)
        self.contentType = try c.decodeIfPresent(ContentType.self, forKey: .contentType) ?? ContentType(rawValue: 0)
        self.platform = try c.decodeIfPresent(PlatformType.self, forKey: .platform) ?? PlatformType(rawValue: 0)
        self.heat = try c.decodeIfPresent(Int.self, forKey: .heat) ?? 0
        self.playCount = try c.decodeIfPresent(Int.self, forKey: .playCount) ?? 0
        self.followCount = try c.decodeIfPresent(Int.self, forKey: .followCount) ?? 0
        self.diggCount = try c.decodeIfPresent(Int.self, forKey: .diggCount) ?? 0
        self.createdAt = try c.decodeIfPresent(String.self, forKey: .createdAt) ?? ""
        self.rightText = try c.decodeIfPresent(String.self, forKey: .rightText) ?? ""
        self.subtitles = try c.decodeIfPresent([String].self, forKey: .subtitles) ?? []
        self.ageGate = try c.decodeIfPresent(Int.self, forKey: .ageGate) ?? 0
        self.isMultiSeason = try c.decodeIfPresent(Bool.self, forKey: .isMultiSeason) ?? false
        self.seasonIndex = try c.decodeIfPresent(Int.self, forKey: .seasonIndex) ?? 0
        self.relatedAlbumId = try c.decodeIfPresent(String.self, forKey: .relatedAlbumId) ?? ""
        self.relatedNovelBookId = try c.decodeIfPresent(String.self, forKey: .relatedNovelBookId) ?? ""
        self.novel = try c.decodeIfPresent(Novel.self, forKey: .novel)
        self.rows = try c.decodeIfPresent([InfoRow].self, forKey: .rows) ?? []
    }
}

/// SeriesDetail 是一部短剧及其分集，由批量读取返回。
public struct SeriesDetail: Codable, Hashable, Sendable {
    public var series: Series?
    public var episodes: [Episode]

    public init(series: Series? = nil, episodes: [Episode] = []) {
        self.series = series
        self.episodes = episodes
    }

    enum CodingKeys: String, CodingKey {
        case series
        case episodes
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.series = try c.decodeIfPresent(Series.self, forKey: .series)
        self.episodes = try c.decodeIfPresent([Episode].self, forKey: .episodes) ?? []
    }
}

/// SeriesReviewItem 是一条剧评（整部剧维度的带分评论，与分集评论面板是
/// 两条流，见 Client.SeriesReviews）。在面板条目字段之外多带：评分
/// （10 分制，服务端 expand.score）、评分后文案（expand.score_suffix_text，
/// 如「观看39分钟后点评」，服务端原文）、作者身份徽章（user_tag 的
/// user_title_info，如「出品方」，含官方给的文字/底色）与 VIP 图标。
public struct SeriesReviewItem: Codable, Hashable, Sendable {
    public var id: String
    public var text: String
    public var userId: String
    public var nickname: String
    public var avatar: String
    public var diggCount: Int
    public var replyCount: Int
    public var createTimestamp: Int
    public var offsetMs: Int
    public var replyToCommentId: String
    public var replyToReplyId: String
    public var replyToUserId: String
    public var replyToNickname: String
    /// Images 是附图/表情包贴纸（common.content.image_data_list），
    /// 纯贴纸评论 Text 为空、只有这一项。
    public var images: [CommentImage]
    public var score: Double
    public var scoreSuffix: String
    public var userTitle: String
    public var userTitleColor: String
    public var userTitleBg: String
    public var vipIcon: String

    public init(id: String = "", text: String = "", userId: String = "", nickname: String = "", avatar: String = "", diggCount: Int = 0, replyCount: Int = 0, createTimestamp: Int = 0, offsetMs: Int = 0, replyToCommentId: String = "", replyToReplyId: String = "", replyToUserId: String = "", replyToNickname: String = "", images: [CommentImage] = [], score: Double = 0, scoreSuffix: String = "", userTitle: String = "", userTitleColor: String = "", userTitleBg: String = "", vipIcon: String = "") {
        self.id = id
        self.text = text
        self.userId = userId
        self.nickname = nickname
        self.avatar = avatar
        self.diggCount = diggCount
        self.replyCount = replyCount
        self.createTimestamp = createTimestamp
        self.offsetMs = offsetMs
        self.replyToCommentId = replyToCommentId
        self.replyToReplyId = replyToReplyId
        self.replyToUserId = replyToUserId
        self.replyToNickname = replyToNickname
        self.images = images
        self.score = score
        self.scoreSuffix = scoreSuffix
        self.userTitle = userTitle
        self.userTitleColor = userTitleColor
        self.userTitleBg = userTitleBg
        self.vipIcon = vipIcon
    }

    enum CodingKeys: String, CodingKey {
        case id
        case text
        case userId = "user_id"
        case nickname
        case avatar
        case diggCount = "digg_count"
        case replyCount = "reply_count"
        case createTimestamp = "create_timestamp"
        case offsetMs = "offset_ms"
        case replyToCommentId = "reply_to_comment_id"
        case replyToReplyId = "reply_to_reply_id"
        case replyToUserId = "reply_to_user_id"
        case replyToNickname = "reply_to_nickname"
        case images
        case score
        case scoreSuffix = "score_suffix"
        case userTitle = "user_title"
        case userTitleColor = "user_title_color"
        case userTitleBg = "user_title_bg"
        case vipIcon = "vip_icon"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.id = try c.decodeIfPresent(String.self, forKey: .id) ?? ""
        self.text = try c.decodeIfPresent(String.self, forKey: .text) ?? ""
        self.userId = try c.decodeIfPresent(String.self, forKey: .userId) ?? ""
        self.nickname = try c.decodeIfPresent(String.self, forKey: .nickname) ?? ""
        self.avatar = try c.decodeIfPresent(String.self, forKey: .avatar) ?? ""
        self.diggCount = try c.decodeIfPresent(Int.self, forKey: .diggCount) ?? 0
        self.replyCount = try c.decodeIfPresent(Int.self, forKey: .replyCount) ?? 0
        self.createTimestamp = try c.decodeIfPresent(Int.self, forKey: .createTimestamp) ?? 0
        self.offsetMs = try c.decodeIfPresent(Int.self, forKey: .offsetMs) ?? 0
        self.replyToCommentId = try c.decodeIfPresent(String.self, forKey: .replyToCommentId) ?? ""
        self.replyToReplyId = try c.decodeIfPresent(String.self, forKey: .replyToReplyId) ?? ""
        self.replyToUserId = try c.decodeIfPresent(String.self, forKey: .replyToUserId) ?? ""
        self.replyToNickname = try c.decodeIfPresent(String.self, forKey: .replyToNickname) ?? ""
        self.images = try c.decodeIfPresent([CommentImage].self, forKey: .images) ?? []
        self.score = try c.decodeIfPresent(Double.self, forKey: .score) ?? 0
        self.scoreSuffix = try c.decodeIfPresent(String.self, forKey: .scoreSuffix) ?? ""
        self.userTitle = try c.decodeIfPresent(String.self, forKey: .userTitle) ?? ""
        self.userTitleColor = try c.decodeIfPresent(String.self, forKey: .userTitleColor) ?? ""
        self.userTitleBg = try c.decodeIfPresent(String.self, forKey: .userTitleBg) ?? ""
        self.vipIcon = try c.decodeIfPresent(String.self, forKey: .vipIcon) ?? ""
    }
}

/// SeriesReviewPage 是剧评流的一页。除评论条目与翻页游标外，首页还带
/// extra 区的整页数据：AI 总结（AiSummary 为总述，AiItems 为分维度）、
/// 筛选标签、可信分与打分人数、收藏数。翻页（带 cursor 的后续页）
/// 时这些字段服务端未必再给，调用方应保留首页的值。
public struct SeriesReviewPage: Codable, Hashable, Sendable {
    public var items: [SeriesReviewItem]
    public var cursor: String
    public var hasMore: Bool
    public var total: Int
    public var aiSummary: String
    public var aiItems: [ReviewAiItem]
    public var filterTags: [ReviewFilterTag]
    public var credibilityScore: Double
    public var credibilityCount: Int
    public var collectorsCount: Int

    public init(items: [SeriesReviewItem] = [], cursor: String = "", hasMore: Bool = false, total: Int = 0, aiSummary: String = "", aiItems: [ReviewAiItem] = [], filterTags: [ReviewFilterTag] = [], credibilityScore: Double = 0, credibilityCount: Int = 0, collectorsCount: Int = 0) {
        self.items = items
        self.cursor = cursor
        self.hasMore = hasMore
        self.total = total
        self.aiSummary = aiSummary
        self.aiItems = aiItems
        self.filterTags = filterTags
        self.credibilityScore = credibilityScore
        self.credibilityCount = credibilityCount
        self.collectorsCount = collectorsCount
    }

    enum CodingKeys: String, CodingKey {
        case items
        case cursor
        case hasMore = "has_more"
        case total
        case aiSummary = "ai_summary"
        case aiItems = "ai_items"
        case filterTags = "filter_tags"
        case credibilityScore = "credibility_score"
        case credibilityCount = "credibility_count"
        case collectorsCount = "collectors_count"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.items = try c.decodeIfPresent([SeriesReviewItem].self, forKey: .items) ?? []
        self.cursor = try c.decodeIfPresent(String.self, forKey: .cursor) ?? ""
        self.hasMore = try c.decodeIfPresent(Bool.self, forKey: .hasMore) ?? false
        self.total = try c.decodeIfPresent(Int.self, forKey: .total) ?? 0
        self.aiSummary = try c.decodeIfPresent(String.self, forKey: .aiSummary) ?? ""
        self.aiItems = try c.decodeIfPresent([ReviewAiItem].self, forKey: .aiItems) ?? []
        self.filterTags = try c.decodeIfPresent([ReviewFilterTag].self, forKey: .filterTags) ?? []
        self.credibilityScore = try c.decodeIfPresent(Double.self, forKey: .credibilityScore) ?? 0
        self.credibilityCount = try c.decodeIfPresent(Int.self, forKey: .credibilityCount) ?? 0
        self.collectorsCount = try c.decodeIfPresent(Int.self, forKey: .collectorsCount) ?? 0
    }
}

/// SeriesReviewSummary 是详情页剧评入口行要的摘要（旧版 book 剧评
/// 接口）：平台原文的人点评文案（如「114人点评」）、打分人数、评论数，
/// 以及首条剧评的评分与正文预览。整页数据走 SeriesReviews。
public struct SeriesReviewSummary: Codable, Hashable, Sendable {
    public var context: String
    public var scoreCount: Int
    public var commentCount: Int
    public var firstScore: Double
    public var firstText: String
    public var hasFirst: Bool

    public init(context: String = "", scoreCount: Int = 0, commentCount: Int = 0, firstScore: Double = 0, firstText: String = "", hasFirst: Bool = false) {
        self.context = context
        self.scoreCount = scoreCount
        self.commentCount = commentCount
        self.firstScore = firstScore
        self.firstText = firstText
        self.hasFirst = hasFirst
    }

    enum CodingKeys: String, CodingKey {
        case context
        case scoreCount = "score_count"
        case commentCount = "comment_count"
        case firstScore = "first_score"
        case firstText = "first_text"
        case hasFirst = "has_first"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.context = try c.decodeIfPresent(String.self, forKey: .context) ?? ""
        self.scoreCount = try c.decodeIfPresent(Int.self, forKey: .scoreCount) ?? 0
        self.commentCount = try c.decodeIfPresent(Int.self, forKey: .commentCount) ?? 0
        self.firstScore = try c.decodeIfPresent(Double.self, forKey: .firstScore) ?? 0
        self.firstText = try c.decodeIfPresent(String.self, forKey: .firstText) ?? ""
        self.hasFirst = try c.decodeIfPresent(Bool.self, forKey: .hasFirst) ?? false
    }
}

/// SeriesStatus 是短剧的发布状态，由 data.video_data.series_status 携带。
///
/// 名称取自官方 App 的枚举 com.dragon.read.rpc.model.SeriesStatus（
/// SeriesUpdating、SeriesEnd、SeriesUpdateTaday、SeriesUpdateStop）；
/// 值 0 和 1 也已在线上实测。
public struct SeriesStatus: RawRepresentable, Codable, Hashable, Sendable {
    public var rawValue: Int

    public init(rawValue: Int) {
        self.rawValue = rawValue
    }

    /// SeriesUpdating 是未完结的短剧（"更新至 N 集"）。
    public static let updating = SeriesStatus(rawValue: 0)
    /// SeriesEnd 是已完结的短剧（"全 N 集"）。
    public static let end = SeriesStatus(rawValue: 1)
    /// SeriesUpdatedToday 是枚举中的“今日更新”状态（推断）。
    public static let updatedToday = SeriesStatus(rawValue: 3)
    /// SeriesUpdateStopped 是枚举中的“停止更新”状态（推断）。
    public static let updateStopped = SeriesStatus(rawValue: 4)
}

/// SeriesSummary 是公开目录中的一行。ID 和标题是稳定字段。
public struct SeriesSummary: Codable, Hashable, Sendable {
    public var id: String
    public var title: String
    public var description: String
    public var coverUrl: String
    /// CoverExpiresAt 是 CoverURL 的签名过期时间（x-expires）；
    /// 过期后要从 API 重新获取封面。
    public var coverExpiresAt: String
    public var episodeCount: Int
    /// Author、Category 和 Words 由分类页的行填充。
    public var author: String
    public var category: String
    public var words: Int
    /// HeatText 是服务端给的热度文案（如 "5418万热度"），来自推荐理由/次要信息行。
    public var heatText: String
    /// Rating 是评分原文（如 "8.4"），只有部分列表面（搜索/榜单）提供。
    public var rating: String
    /// Tags 是分类名以 "·" 连接的标签串（如 "剧情·重生·逆袭"）。
    public var tags: String
    /// PlayCount 是播放量（series_play_cnt / play_cnt），可用时填充。
    /// JSON 名用 list_play_count，避免与 Series.PlayCount（play_count）冲突。
    public var listPlayCount: Int
    /// PlatformCode 是 video_platform（0=书籍/有声书，其余为视频平台），列表面可用时填充。
    /// JSON 名用 platform_code，避免与 Series.Platform（同名 platform）冲突。
    public var platformCode: Int
    /// TotalPrice 是书籍的整本币价（total_price），>0 表示该书参与金币付费；
    /// 0 表示免费。只在书籍列表面（分类落地页）填充。
    public var totalPrice: Int
    /// AudioBookIDs 是该小说关联的真人有声书 book_id 列表
    /// （related_audio_bookids），只在书籍列表面填充。
    public var audioBookIds: [String]

    public init(id: String = "", title: String = "", description: String = "", coverUrl: String = "", coverExpiresAt: String = "", episodeCount: Int = 0, author: String = "", category: String = "", words: Int = 0, heatText: String = "", rating: String = "", tags: String = "", listPlayCount: Int = 0, platformCode: Int = 0, totalPrice: Int = 0, audioBookIds: [String] = []) {
        self.id = id
        self.title = title
        self.description = description
        self.coverUrl = coverUrl
        self.coverExpiresAt = coverExpiresAt
        self.episodeCount = episodeCount
        self.author = author
        self.category = category
        self.words = words
        self.heatText = heatText
        self.rating = rating
        self.tags = tags
        self.listPlayCount = listPlayCount
        self.platformCode = platformCode
        self.totalPrice = totalPrice
        self.audioBookIds = audioBookIds
    }

    enum CodingKeys: String, CodingKey {
        case id
        case title
        case description
        case coverUrl = "cover_url"
        case coverExpiresAt = "cover_expires_at"
        case episodeCount = "episode_count"
        case author
        case category
        case words
        case heatText = "heat_text"
        case rating
        case tags
        case listPlayCount = "list_play_count"
        case platformCode = "platform_code"
        case totalPrice = "total_price"
        case audioBookIds = "audio_book_ids"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.id = try c.decodeIfPresent(String.self, forKey: .id) ?? ""
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.description = try c.decodeIfPresent(String.self, forKey: .description) ?? ""
        self.coverUrl = try c.decodeIfPresent(String.self, forKey: .coverUrl) ?? ""
        self.coverExpiresAt = try c.decodeIfPresent(String.self, forKey: .coverExpiresAt) ?? ""
        self.episodeCount = try c.decodeIfPresent(Int.self, forKey: .episodeCount) ?? 0
        self.author = try c.decodeIfPresent(String.self, forKey: .author) ?? ""
        self.category = try c.decodeIfPresent(String.self, forKey: .category) ?? ""
        self.words = try c.decodeIfPresent(Int.self, forKey: .words) ?? 0
        self.heatText = try c.decodeIfPresent(String.self, forKey: .heatText) ?? ""
        self.rating = try c.decodeIfPresent(String.self, forKey: .rating) ?? ""
        self.tags = try c.decodeIfPresent(String.self, forKey: .tags) ?? ""
        self.listPlayCount = try c.decodeIfPresent(Int.self, forKey: .listPlayCount) ?? 0
        self.platformCode = try c.decodeIfPresent(Int.self, forKey: .platformCode) ?? 0
        self.totalPrice = try c.decodeIfPresent(Int.self, forKey: .totalPrice) ?? 0
        self.audioBookIds = try c.decodeIfPresent([String].self, forKey: .audioBookIds) ?? []
    }
}

/// ShareInfo 是官方分享面板点开时服务端现生成的分享载荷
/// （GET /reading/user/share/info/v1/，见 sdk.ShareInfo）。
/// 字段原样透传上游 ShareInfo/ShareBookInfo，调用方按官方
/// 组装口径拼 title/desc/link/image，不要自己造短链：
///   - 小说 title = Text 非空取 Text，否则「推荐一本好书《BookName》」；
///     desc = SubText 非空取 SubText，否则 BookAbstract；
///     image = ThumbURL；link = ShareURL（ShortURL 为短链形态）。
///   - 短剧 title = BookTitleFmt 以剧名格式化（如「跟我一起免费看
///     《%s》」），缺失时同式兜底；desc = SubText 或 BookAbstract；
///     image = ThumbURL；link = ShareURL。
///
/// ClipboardText 是官方「复制链接」整段文案（含口令/短链），
/// CopyLinkText 是复制链接标题文案。Schema 是唤起官方 App 的
/// dragon8662:// 深链，第三方分享不要用它当 link（微信打不开）。
/// DetailOptShareURL、PosterWithQRCodeText、PosterNoQRCodeText、
/// WeiboShareText、ScreenshotURL 是官方详情/海报/微博/截图分享
/// 字段，原样透传，上游未下发时为空。
public struct ShareInfo: Codable, Hashable, Sendable {
    public var text: String
    public var subText: String
    public var shareUrl: String
    public var shortUrl: String
    public var detailOptShareUrl: String
    public var schema: String
    public var clipboardText: String
    public var copyLinkText: String
    public var coverUrl: String
    public var posterCoverUrl: String
    public var videoCoverUrl: String
    public var screenshotUrl: String
    public var posterWithQrcodeText: String
    public var posterNoQrcodeText: String
    public var weiboShareText: String
    public var uniqueShareId: String
    public var hasLandingPage: Bool
    public var status: Int
    public var bookId: String
    public var bookName: String
    public var bookTitleFmt: String
    public var bookAbstract: String
    public var thumbUrl: String
    public var author: String
    public var category: String
    public var tags: String
    public var serialCount: Int

    public init(text: String = "", subText: String = "", shareUrl: String = "", shortUrl: String = "", detailOptShareUrl: String = "", schema: String = "", clipboardText: String = "", copyLinkText: String = "", coverUrl: String = "", posterCoverUrl: String = "", videoCoverUrl: String = "", screenshotUrl: String = "", posterWithQrcodeText: String = "", posterNoQrcodeText: String = "", weiboShareText: String = "", uniqueShareId: String = "", hasLandingPage: Bool = false, status: Int = 0, bookId: String = "", bookName: String = "", bookTitleFmt: String = "", bookAbstract: String = "", thumbUrl: String = "", author: String = "", category: String = "", tags: String = "", serialCount: Int = 0) {
        self.text = text
        self.subText = subText
        self.shareUrl = shareUrl
        self.shortUrl = shortUrl
        self.detailOptShareUrl = detailOptShareUrl
        self.schema = schema
        self.clipboardText = clipboardText
        self.copyLinkText = copyLinkText
        self.coverUrl = coverUrl
        self.posterCoverUrl = posterCoverUrl
        self.videoCoverUrl = videoCoverUrl
        self.screenshotUrl = screenshotUrl
        self.posterWithQrcodeText = posterWithQrcodeText
        self.posterNoQrcodeText = posterNoQrcodeText
        self.weiboShareText = weiboShareText
        self.uniqueShareId = uniqueShareId
        self.hasLandingPage = hasLandingPage
        self.status = status
        self.bookId = bookId
        self.bookName = bookName
        self.bookTitleFmt = bookTitleFmt
        self.bookAbstract = bookAbstract
        self.thumbUrl = thumbUrl
        self.author = author
        self.category = category
        self.tags = tags
        self.serialCount = serialCount
    }

    enum CodingKeys: String, CodingKey {
        case text
        case subText = "sub_text"
        case shareUrl = "share_url"
        case shortUrl = "short_url"
        case detailOptShareUrl = "detail_opt_share_url"
        case schema
        case clipboardText = "clipboard_text"
        case copyLinkText = "copy_link_text"
        case coverUrl = "cover_url"
        case posterCoverUrl = "poster_cover_url"
        case videoCoverUrl = "video_cover_url"
        case screenshotUrl = "screenshot_url"
        case posterWithQrcodeText = "poster_with_qrcode_text"
        case posterNoQrcodeText = "poster_no_qrcode_text"
        case weiboShareText = "weibo_share_text"
        case uniqueShareId = "unique_share_id"
        case hasLandingPage = "has_landing_page"
        case status
        case bookId = "book_id"
        case bookName = "book_name"
        case bookTitleFmt = "book_title_fmt"
        case bookAbstract = "book_abstract"
        case thumbUrl = "thumb_url"
        case author
        case category
        case tags
        case serialCount = "serial_count"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.text = try c.decodeIfPresent(String.self, forKey: .text) ?? ""
        self.subText = try c.decodeIfPresent(String.self, forKey: .subText) ?? ""
        self.shareUrl = try c.decodeIfPresent(String.self, forKey: .shareUrl) ?? ""
        self.shortUrl = try c.decodeIfPresent(String.self, forKey: .shortUrl) ?? ""
        self.detailOptShareUrl = try c.decodeIfPresent(String.self, forKey: .detailOptShareUrl) ?? ""
        self.schema = try c.decodeIfPresent(String.self, forKey: .schema) ?? ""
        self.clipboardText = try c.decodeIfPresent(String.self, forKey: .clipboardText) ?? ""
        self.copyLinkText = try c.decodeIfPresent(String.self, forKey: .copyLinkText) ?? ""
        self.coverUrl = try c.decodeIfPresent(String.self, forKey: .coverUrl) ?? ""
        self.posterCoverUrl = try c.decodeIfPresent(String.self, forKey: .posterCoverUrl) ?? ""
        self.videoCoverUrl = try c.decodeIfPresent(String.self, forKey: .videoCoverUrl) ?? ""
        self.screenshotUrl = try c.decodeIfPresent(String.self, forKey: .screenshotUrl) ?? ""
        self.posterWithQrcodeText = try c.decodeIfPresent(String.self, forKey: .posterWithQrcodeText) ?? ""
        self.posterNoQrcodeText = try c.decodeIfPresent(String.self, forKey: .posterNoQrcodeText) ?? ""
        self.weiboShareText = try c.decodeIfPresent(String.self, forKey: .weiboShareText) ?? ""
        self.uniqueShareId = try c.decodeIfPresent(String.self, forKey: .uniqueShareId) ?? ""
        self.hasLandingPage = try c.decodeIfPresent(Bool.self, forKey: .hasLandingPage) ?? false
        self.status = try c.decodeIfPresent(Int.self, forKey: .status) ?? 0
        self.bookId = try c.decodeIfPresent(String.self, forKey: .bookId) ?? ""
        self.bookName = try c.decodeIfPresent(String.self, forKey: .bookName) ?? ""
        self.bookTitleFmt = try c.decodeIfPresent(String.self, forKey: .bookTitleFmt) ?? ""
        self.bookAbstract = try c.decodeIfPresent(String.self, forKey: .bookAbstract) ?? ""
        self.thumbUrl = try c.decodeIfPresent(String.self, forKey: .thumbUrl) ?? ""
        self.author = try c.decodeIfPresent(String.self, forKey: .author) ?? ""
        self.category = try c.decodeIfPresent(String.self, forKey: .category) ?? ""
        self.tags = try c.decodeIfPresent(String.self, forKey: .tags) ?? ""
        self.serialCount = try c.decodeIfPresent(Int.self, forKey: .serialCount) ?? 0
    }
}

/// ShortFilterPage 是符合筛选条件的短剧的一页。
public struct ShortFilterPage: Codable, Hashable, Sendable {
    public var items: [SeriesSummary]
    public var hasMore: Bool
    /// Cursor 用于续取列表；它携带已展示的短剧，服务端会跳过它们。
    public var cursor: String

    public init(items: [SeriesSummary] = [], hasMore: Bool = false, cursor: String = "") {
        self.items = items
        self.hasMore = hasMore
        self.cursor = cursor
    }

    enum CodingKeys: String, CodingKey {
        case items
        case hasMore = "has_more"
        case cursor
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.items = try c.decodeIfPresent([SeriesSummary].self, forKey: .items) ?? []
        self.hasMore = try c.decodeIfPresent(Bool.self, forKey: .hasMore) ?? false
        self.cursor = try c.decodeIfPresent(String.self, forKey: .cursor) ?? ""
    }
}

/// ShortRanking 是短剧榜单的一页。
public struct ShortRanking: Codable, Hashable, Sendable {
    /// Contents 是该页的目录：每个内容及其各个榜。
    public var contents: [RankContent]
    /// Content 和 Board 是本页对应的 ID。
    public var content: String
    public var board: String
    /// Version 是服务端上报的榜单版本。
    public var version: String
    public var items: [RankItem]
    public var hasMore: Bool
    public var cursor: String

    public init(contents: [RankContent] = [], content: String = "", board: String = "", version: String = "", items: [RankItem] = [], hasMore: Bool = false, cursor: String = "") {
        self.contents = contents
        self.content = content
        self.board = board
        self.version = version
        self.items = items
        self.hasMore = hasMore
        self.cursor = cursor
    }

    enum CodingKeys: String, CodingKey {
        case contents
        case content
        case board
        case version
        case items
        case hasMore = "has_more"
        case cursor
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.contents = try c.decodeIfPresent([RankContent].self, forKey: .contents) ?? []
        self.content = try c.decodeIfPresent(String.self, forKey: .content) ?? ""
        self.board = try c.decodeIfPresent(String.self, forKey: .board) ?? ""
        self.version = try c.decodeIfPresent(String.self, forKey: .version) ?? ""
        self.items = try c.decodeIfPresent([RankItem].self, forKey: .items) ?? []
        self.hasMore = try c.decodeIfPresent(Bool.self, forKey: .hasMore) ?? false
        self.cursor = try c.decodeIfPresent(String.self, forKey: .cursor) ?? ""
    }
}

/// Stream 是媒体模型中的一个表示形式。Protected
/// 标记官方客户端在内部解密的表示形式；sdk.ContentKey 从模型的 KeyMaterial
/// 还原它的密钥。
public struct Stream: Codable, Hashable, Sendable {
    /// Definition 是分辨率标签（"720p"）；Quality 是服务端的画质标签
    /// （"normal"）。
    public var definition: String
    public var quality: String
    public var codec: String
    public var width: Int
    public var height: Int
    /// Bitrate 的单位是 bit/s；Size 是文件大小，单位是字节。
    public var bitrate: Int
    public var size: Int
    /// BackupURL 是同一文件的第二个 CDN 地址（BackupURLs 的首个，
    /// 为旧调用方保留）；BackupURLs 是全部备用 CDN 地址（不含 URL
    /// 本身、已去重），下载传输在主地址限速/失败时逐个轮换。
    public var url: String
    public var backupUrl: String
    public var backupUrls: [String]
    /// HLS 标记 m3u8 播放列表；Dash 标记分段（DASH）的表示形式。
    public var hls: Bool
    public var dash: Bool
    public var protected: Bool
    /// Encryption 是受保护流的加密方案，例如 "cenc-aes-ctr"。
    public var encryption: String

    public init(definition: String = "", quality: String = "", codec: String = "", width: Int = 0, height: Int = 0, bitrate: Int = 0, size: Int = 0, url: String = "", backupUrl: String = "", backupUrls: [String] = [], hls: Bool = false, dash: Bool = false, protected: Bool = false, encryption: String = "") {
        self.definition = definition
        self.quality = quality
        self.codec = codec
        self.width = width
        self.height = height
        self.bitrate = bitrate
        self.size = size
        self.url = url
        self.backupUrl = backupUrl
        self.backupUrls = backupUrls
        self.hls = hls
        self.dash = dash
        self.protected = protected
        self.encryption = encryption
    }

    enum CodingKeys: String, CodingKey {
        case definition
        case quality
        case codec
        case width
        case height
        case bitrate
        case size
        case url
        case backupUrl = "backup_url"
        case backupUrls = "backup_urls"
        case hls
        case dash
        case protected
        case encryption
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.definition = try c.decodeIfPresent(String.self, forKey: .definition) ?? ""
        self.quality = try c.decodeIfPresent(String.self, forKey: .quality) ?? ""
        self.codec = try c.decodeIfPresent(String.self, forKey: .codec) ?? ""
        self.width = try c.decodeIfPresent(Int.self, forKey: .width) ?? 0
        self.height = try c.decodeIfPresent(Int.self, forKey: .height) ?? 0
        self.bitrate = try c.decodeIfPresent(Int.self, forKey: .bitrate) ?? 0
        self.size = try c.decodeIfPresent(Int.self, forKey: .size) ?? 0
        self.url = try c.decodeIfPresent(String.self, forKey: .url) ?? ""
        self.backupUrl = try c.decodeIfPresent(String.self, forKey: .backupUrl) ?? ""
        self.backupUrls = try c.decodeIfPresent([String].self, forKey: .backupUrls) ?? []
        self.hls = try c.decodeIfPresent(Bool.self, forKey: .hls) ?? false
        self.dash = try c.decodeIfPresent(Bool.self, forKey: .dash) ?? false
        self.protected = try c.decodeIfPresent(Bool.self, forKey: .protected) ?? false
        self.encryption = try c.decodeIfPresent(String.self, forKey: .encryption) ?? ""
    }
}

/// Suggestion 是一条搜索建议。Text 是搜索框显示的文本；
/// Keyword 是它提交的内容（直达行为内容 ID）。
public struct Suggestion: Codable, Hashable, Sendable {
    public var text: String
    public var keyword: String
    /// Kind 是服务端的行类型，原样透传。
    public var kind: Int

    public init(text: String = "", keyword: String = "", kind: Int = 0) {
        self.text = text
        self.keyword = keyword
        self.kind = kind
    }

    enum CodingKeys: String, CodingKey {
        case text
        case keyword
        case kind
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.text = try c.decodeIfPresent(String.self, forKey: .text) ?? ""
        self.keyword = try c.decodeIfPresent(String.self, forKey: .keyword) ?? ""
        self.kind = try c.decodeIfPresent(Int.self, forKey: .kind) ?? 0
    }
}

/// ToneEntry 是音色表里的一条可选音色。
public struct ToneEntry: Codable, Hashable, Sendable {
    /// ID 是 TTS 音色 id（>0）；真人主播条目为 0。
    public var id: Int
    /// Title 是展示名：TTS 如「成熟大叔音升级版」，真人如「主播：海风飨风林」。
    public var title: String
    /// Description 是 TTS 音色的风格短描述（如「超自然」），真人条目为空。
    public var description: String
    /// Badge 是 TTS 音色的角标（如「多角色」），无角标时为空。
    public var badge: String
    /// Human 表示真人主播条目：收听它要切到 ABookID 那本有声书以
    /// tone_id=0 播放（章节按序号与小说对齐）。TTS 条目为 false，
    /// 直接在小说 id 上以 tone_id=ID 播放。
    public var human: Bool
    /// ABookID 是真人主播的有声书 id；TTS 条目为空。
    public var abookId: String

    public init(id: Int = 0, title: String = "", description: String = "", badge: String = "", human: Bool = false, abookId: String = "") {
        self.id = id
        self.title = title
        self.description = description
        self.badge = badge
        self.human = human
        self.abookId = abookId
    }

    enum CodingKeys: String, CodingKey {
        case id
        case title
        case description
        case badge
        case human
        case abookId = "abook_id"
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.id = try c.decodeIfPresent(Int.self, forKey: .id) ?? 0
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.description = try c.decodeIfPresent(String.self, forKey: .description) ?? ""
        self.badge = try c.decodeIfPresent(String.self, forKey: .badge) ?? ""
        self.human = try c.decodeIfPresent(Bool.self, forKey: .human) ?? false
        self.abookId = try c.decodeIfPresent(String.self, forKey: .abookId) ?? ""
    }
}

/// ToneInfo 是有声书的音色信息：这本书是否有可播的音色，
/// 以及（当本书本身是有声书时）它对应的小说 book_id。
public struct ToneInfo: Codable, Hashable, Sendable {
    public var relateNovelId: String
    public var hasTones: Bool
    /// HasAudioTones 表示本书有真人主播录制音色（audio_tones 非空）：
    /// 这类书 playinfo 用 tone_id=0 即主播原声。
    public var hasAudioTones: Bool
    /// RecommendTone 是服务端推荐的 TTS 音色 id（recommend_tone）；
    /// 纯 TTS 书没有 0 号音色，playinfo 必须传真实音色 id。
    public var recommendTone: Int
    /// TTSToneIDs 是本书可用的 TTS 音色 id 列表（tts_tones）。
    public var ttsToneIds: [Int]
    /// Tones 是完整的音色表（真人主播在前、TTS 在后），带名称，供
    /// 调用方做音色选择。注意音色表要查「小说 id」的那份：小说的真人
    /// 主播是独立的有声书（ABookID），TTS 音色挂在小说 id 下；有声书
    /// 自身的音色表里 audio_tones 只含它自己。
    public var tones: [ToneEntry]

    public init(relateNovelId: String = "", hasTones: Bool = false, hasAudioTones: Bool = false, recommendTone: Int = 0, ttsToneIds: [Int] = [], tones: [ToneEntry] = []) {
        self.relateNovelId = relateNovelId
        self.hasTones = hasTones
        self.hasAudioTones = hasAudioTones
        self.recommendTone = recommendTone
        self.ttsToneIds = ttsToneIds
        self.tones = tones
    }

    enum CodingKeys: String, CodingKey {
        case relateNovelId = "relate_novel_id"
        case hasTones = "has_tones"
        case hasAudioTones = "has_audio_tones"
        case recommendTone = "recommend_tone"
        case ttsToneIds = "tts_tone_ids"
        case tones
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.relateNovelId = try c.decodeIfPresent(String.self, forKey: .relateNovelId) ?? ""
        self.hasTones = try c.decodeIfPresent(Bool.self, forKey: .hasTones) ?? false
        self.hasAudioTones = try c.decodeIfPresent(Bool.self, forKey: .hasAudioTones) ?? false
        self.recommendTone = try c.decodeIfPresent(Int.self, forKey: .recommendTone) ?? 0
        self.ttsToneIds = try c.decodeIfPresent([Int].self, forKey: .ttsToneIds) ?? []
        self.tones = try c.decodeIfPresent([ToneEntry].self, forKey: .tones) ?? []
    }
}

/// Work 是某人出演的一部短剧。
public struct Work: Codable, Hashable, Sendable {
    public var seriesId: String
    public var title: String
    public var description: String
    public var coverUrl: String
    public var coverExpiresAt: String
    public var episodeCount: Int
    /// Tags 是卡片上的各行，例如 "爱情" 和 "70集"。
    public var tags: [String]
    /// Heat 是短剧的原始热度分；Plays 是其播放量。
    public var heat: Int
    public var plays: Int

    public init(seriesId: String = "", title: String = "", description: String = "", coverUrl: String = "", coverExpiresAt: String = "", episodeCount: Int = 0, tags: [String] = [], heat: Int = 0, plays: Int = 0) {
        self.seriesId = seriesId
        self.title = title
        self.description = description
        self.coverUrl = coverUrl
        self.coverExpiresAt = coverExpiresAt
        self.episodeCount = episodeCount
        self.tags = tags
        self.heat = heat
        self.plays = plays
    }

    enum CodingKeys: String, CodingKey {
        case seriesId = "series_id"
        case title
        case description
        case coverUrl = "cover_url"
        case coverExpiresAt = "cover_expires_at"
        case episodeCount = "episode_count"
        case tags
        case heat
        case plays
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.seriesId = try c.decodeIfPresent(String.self, forKey: .seriesId) ?? ""
        self.title = try c.decodeIfPresent(String.self, forKey: .title) ?? ""
        self.description = try c.decodeIfPresent(String.self, forKey: .description) ?? ""
        self.coverUrl = try c.decodeIfPresent(String.self, forKey: .coverUrl) ?? ""
        self.coverExpiresAt = try c.decodeIfPresent(String.self, forKey: .coverExpiresAt) ?? ""
        self.episodeCount = try c.decodeIfPresent(Int.self, forKey: .episodeCount) ?? 0
        self.tags = try c.decodeIfPresent([String].self, forKey: .tags) ?? []
        self.heat = try c.decodeIfPresent(Int.self, forKey: .heat) ?? 0
        self.plays = try c.decodeIfPresent(Int.self, forKey: .plays) ?? 0
    }
}

/// WorkPage 是某人作品的一页（主页上的剧作）。
public struct WorkPage: Codable, Hashable, Sendable {
    public var items: [Work]
    public var hasMore: Bool
    public var cursor: String

    public init(items: [Work] = [], hasMore: Bool = false, cursor: String = "") {
        self.items = items
        self.hasMore = hasMore
        self.cursor = cursor
    }

    enum CodingKeys: String, CodingKey {
        case items
        case hasMore = "has_more"
        case cursor
    }

    public init(from decoder: Decoder) throws {
        let c = try decoder.container(keyedBy: CodingKeys.self)
        self.items = try c.decodeIfPresent([Work].self, forKey: .items) ?? []
        self.hasMore = try c.decodeIfPresent(Bool.self, forKey: .hasMore) ?? false
        self.cursor = try c.decodeIfPresent(String.self, forKey: .cursor) ?? ""
    }
}

/// DiscoverOptions 选择一个发现页。Channel 是书城频道名，空频道即推荐。
/// Cursor 是上一页给出的令牌。
public struct DiscoverOptions: Encodable, Hashable, Sendable {
    public var cursor: String?
    public var channel: String?

    public init(cursor: String? = nil, channel: String? = nil) {
        self.cursor = cursor
        self.channel = channel
    }
}

/// SearchOptions 选择一个搜索页。Tab 取值为综合、剧集、视频、讨论、小说、
/// 用户或听书，空 tab 即综合。Cursor 是下一个偏移量。
public struct SearchOptions: Encodable, Hashable, Sendable {
    public var cursor: String?
    public var pageSize: Int?
    public var tab: String?
    /// Filters 把综合 tab 收窄到 SearchFilter* 值；选多个时互相放宽。
    /// 游标不携带这些筛选，所以要连同游标传入相同的筛选。
    public var filters: [String]?

    public init(cursor: String? = nil, pageSize: Int? = nil, tab: String? = nil, filters: [String]? = nil) {
        self.cursor = cursor
        self.pageSize = pageSize
        self.tab = tab
        self.filters = filters
    }
}

/// EpisodeOptions 选择一个分集页。游标不在第 1 阶段的范围内。
public struct EpisodeOptions: Encodable, Hashable, Sendable {
    public var cursor: String?
    public var pageSize: Int?

    public init(cursor: String? = nil, pageSize: Int? = nil) {
        self.cursor = cursor
        self.pageSize = pageSize
    }
}

/// DanmakuOptions 选择一页弹幕。
///
/// Cursor 是上一页给出的令牌。Cursor 为空时，从 StartMs（这一集的播放位置，
/// 单位毫秒）读起，0 即开头；播放器拖动进度条后，用新的位置重新读。
/// 服务端从包含这个位置的那一段开始返回，所以第一页可能带着这个位置之前
/// 一点的弹幕。Cursor 和 StartMs 只能给一个。
///
/// PageSize 是一页最多几条，0 取官方播放器的 90；服务端每页给出的条数有上限，
/// 再大也不会更多。
public struct DanmakuOptions: Encodable, Hashable, Sendable {
    public var cursor: String?
    public var startMs: Int?
    public var pageSize: Int?

    public init(cursor: String? = nil, startMs: Int? = nil, pageSize: Int? = nil) {
        self.cursor = cursor
        self.startMs = startMs
        self.pageSize = pageSize
    }
}

/// LandingOptions 选择一个分类落地页。
///
/// Tab 是 Categories 给出的 tab 值：8（全部，默认）、1（男生）或 0（女生）。
/// Filters 把 CategoryPage.Filters 中的筛选组键（book_status、sort_by、
/// sub_category、word_type）映射到该组的某个选项值。
/// Cursor 是上一页的 NextOffset。
public struct LandingOptions: Encodable, Hashable, Sendable {
    public var tab: String?
    public var filters: [String: String]?
    public var cursor: String?

    public init(tab: String? = nil, filters: [String: String]? = nil, cursor: String? = nil) {
        self.tab = tab
        self.filters = filters
        self.cursor = cursor
    }
}

/// NewReleaseQuery 选择上新日历中的一天：Date 格式为 YYYYMMDD（空即今天），
/// Cursor 是上一页的 Cursor，它带有所在的日期。
public struct NewReleaseQuery: Encodable, Hashable, Sendable {
    public var date: String?
    public var cursor: String?

    public init(date: String? = nil, cursor: String? = nil) {
        self.date = date
        self.cursor = cursor
    }
}

/// ShortFilterQuery 在筛选页（筛选）上挑选短剧。
///
/// Selections 把 FilterRow.Key 映射到选中的选项 Values；缺省的行即全部。
/// Cursor 是上一页的 Cursor。
public struct ShortFilterQuery: Encodable, Hashable, Sendable {
    public var selections: [String: [String]]?
    public var cursor: String?

    public init(selections: [String: [String]]? = nil, cursor: String? = nil) {
        self.selections = selections
        self.cursor = cursor
    }
}

/// ShortRankQuery 选择一个短剧榜单。Content 是 RankContent ID（all、human、
/// comic_series_rank、ai_playlet、series_album；空即 all），
/// Board 是它的某个 RankBoard ID（空即服务端对该 content 的默认值）。
/// Cursor 是上一页的 Cursor。
public struct ShortRankQuery: Encodable, Hashable, Sendable {
    public var content: String?
    public var board: String?
    public var cursor: String?

    public init(content: String? = nil, board: String? = nil, cursor: String? = nil) {
        self.content = content
        self.board = board
        self.cursor = cursor
    }
}

/// CommentOptions 选择 comment/list 的一个时间窗口。StartOffsetMs 是窗口
/// 在分集时间轴上的起始毫秒（首窗为 0，之后用上一窗的 NextStartMs）；
/// Cursor 是上一窗给出的游标（首窗为空）；DurationMs 是分集总时长毫秒。
public struct CommentOptions: Encodable, Hashable, Sendable {
    public var startOffsetMs: Int?
    public var cursor: String?
    public var durationMs: Int?

    public init(startOffsetMs: Int? = nil, cursor: String? = nil, durationMs: Int? = nil) {
        self.startOffsetMs = startOffsetMs
        self.cursor = cursor
        self.durationMs = durationMs
    }
}

/// PanelCommentOptions 是评论面板流的一页请求。Cursor 是上一页给出的
/// 游标（首页为空）；Count 是每页条数（<=0 时用官方默认 10）。
public struct PanelCommentOptions: Encodable, Hashable, Sendable {
    public var cursor: String?
    public var count: Int?

    public init(cursor: String? = nil, count: Int? = nil) {
        self.cursor = cursor
        self.count = count
    }
}

/// ReplyCommentOptions 是二级回复流的一页请求。Cursor 是上一页给出的
/// 游标（首页为空）；Count 是每页条数（<=0 时用官方默认 10）。
public struct ReplyCommentOptions: Encodable, Hashable, Sendable {
    public var cursor: String?
    public var count: Int?

    public init(cursor: String? = nil, count: Int? = nil) {
        self.cursor = cursor
        self.count = count
    }
}

/// SeriesReviewOptions 是剧评流的一页请求。Cursor 是上一页给出的游标
/// （首页为空，服务端原样回传）；Count 是每页条数（<=0 时用 10）；
/// TagID 非空时按该筛选标签过滤（extra.filter_tag 里的 tag_id）。
public struct SeriesReviewOptions: Encodable, Hashable, Sendable {
    public var cursor: String?
    public var count: Int?
    public var tagId: String?

    public init(cursor: String? = nil, count: Int? = nil, tagId: String? = nil) {
        self.cursor = cursor
        self.count = count
        self.tagId = tagId
    }

    enum CodingKeys: String, CodingKey {
        case cursor
        case count
        case tagId = "tag_id"
    }
}

/// SeriesReviewReplyOptions 是剧评二级回复流的一页请求。
public struct SeriesReviewReplyOptions: Encodable, Hashable, Sendable {
    public var cursor: String?
    public var count: Int?

    public init(cursor: String? = nil, count: Int? = nil) {
        self.cursor = cursor
        self.count = count
    }
}

/// BookDirectoryOptions 是目录增量校验参数：填上次落盘的三个 md5
/// （BookDirectory 的 BookInfoMD5/CatalogMD5/ItemListMD5），命中的段
/// 服务端不再下发（见 model.BookDirectory）。全空 = 全量拉取。
public struct BookDirectoryOptions: Encodable, Hashable, Sendable {
    public var bookInfoMd5: String?
    public var catalogMd5: String?
    public var itemListMd5: String?

    public init(bookInfoMd5: String? = nil, catalogMd5: String? = nil, itemListMd5: String? = nil) {
        self.bookInfoMd5 = bookInfoMd5
        self.catalogMd5 = catalogMd5
        self.itemListMd5 = itemListMd5
    }

    enum CodingKeys: String, CodingKey {
        case bookInfoMd5 = "book_info_md5"
        case catalogMd5 = "catalog_md5"
        case itemListMd5 = "item_list_md5"
    }
}

/// NovelCommentOptions 是书评/章评一页请求。Offset 是上一页给出的
/// NextOffset（首页 0）；Count <=0 时用 10。
public struct NovelCommentOptions: Encodable, Hashable, Sendable {
    public var offset: Int?
    public var count: Int?

    public init(offset: Int? = nil, count: Int? = nil) {
        self.offset = offset
        self.count = count
    }
}

/// NovelCommentReplyOptions 是二级/三级回复全量列表的一页请求。
/// Offset 是上一页给出的 NextOffset（首页 0）；Count <=0 时用 20
/// （服务端 50/页实测可取，热帖建议 50 减少往返）。ServiceID 取
/// 父条目的 ServiceID（书评实测 2、章评 4），服务端必传、缺失回
/// 101003；<=0 时按书评的 2 发送。
public struct NovelCommentReplyOptions: Encodable, Hashable, Sendable {
    public var offset: Int?
    public var count: Int?
    public var serviceId: Int?

    public init(offset: Int? = nil, count: Int? = nil, serviceId: Int? = nil) {
        self.offset = offset
        self.count = count
        self.serviceId = serviceId
    }

    enum CodingKeys: String, CodingKey {
        case offset
        case count
        case serviceId = "service_id"
    }
}

/// ShareInfoOptions 是 ShareInfo 的请求参数，口径对齐官方
/// Java 层构造（参考实现，未复制代码）：
///   - 小说/有声：ShareType + GroupID=book_id 即可，官方不带
///     entrance；有声另可带 ToneID。
///   - 短剧：ShareTypeVideo + GroupID=series_id，另带 AlbumID、
///     CurrentChapterID=当前集 episode_id、FirstChapterID=首集
///     episode_id、Entrance（如 video_detail_share_button /
///     video_player_share_button）、ShareTimestamp。
public struct ShareInfoOptions: Encodable, Hashable, Sendable {
    public var shareType: Int?
    public var groupId: String?
    public var albumId: String?
    public var currentChapterId: String?
    public var firstChapterId: String?
    public var entrance: String?
    public var toneId: Int?
    public var shareTimestamp: Int?
    public var shareChannel: String?
    public var onlyShareStatus: Bool?
    public var itemId: String?
    /// VideoType 对齐官方 VideoDetailVideoType：0 Default、1 PUGC。
    /// 官方短剧分享恒带（非 PUGC 为 0），故用指针区分未传与 0。
    public var videoType: Int?

    public init(shareType: Int? = nil, groupId: String? = nil, albumId: String? = nil, currentChapterId: String? = nil, firstChapterId: String? = nil, entrance: String? = nil, toneId: Int? = nil, shareTimestamp: Int? = nil, shareChannel: String? = nil, onlyShareStatus: Bool? = nil, itemId: String? = nil, videoType: Int? = nil) {
        self.shareType = shareType
        self.groupId = groupId
        self.albumId = albumId
        self.currentChapterId = currentChapterId
        self.firstChapterId = firstChapterId
        self.entrance = entrance
        self.toneId = toneId
        self.shareTimestamp = shareTimestamp
        self.shareChannel = shareChannel
        self.onlyShareStatus = onlyShareStatus
        self.itemId = itemId
        self.videoType = videoType
    }

    enum CodingKeys: String, CodingKey {
        case shareType = "share_type"
        case groupId = "group_id"
        case albumId = "album_id"
        case currentChapterId = "current_chapter_id"
        case firstChapterId = "first_chapter_id"
        case entrance
        case toneId = "tone_id"
        case shareTimestamp = "share_timestamp"
        case shareChannel = "share_channel"
        case onlyShareStatus = "only_share_status"
        case itemId = "item_id"
        case videoType = "video_type"
    }
}
