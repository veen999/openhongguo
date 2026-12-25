// 由 go run ./bindings/mobile/gen 生成，请勿手工修改。

part of '../openhongguo.dart';

/// Album 是多季的合集，来自 /novel/player/album_detail/v1/。
class Album {
  final String id;
  final String title;
  final String description;
  final String coverUrl;
  final String coverExpiresAt;
  final int seasonCount;
  final List<Season> seasons;

  const Album({
    this.id = '',
    this.title = '',
    this.description = '',
    this.coverUrl = '',
    this.coverExpiresAt = '',
    this.seasonCount = 0,
    this.seasons = const [],
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory Album.fromJson(Map<String, dynamic> j) => Album(
        id: _asString(j['id']),
        title: _asString(j['title']),
        description: _asString(j['description']),
        coverUrl: _asString(j['cover_url']),
        coverExpiresAt: _asString(j['cover_expires_at']),
        seasonCount: _asInt(j['season_count']),
        seasons: _asList(j['seasons'], (e) => Season.fromJson(_asMap(e))),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'id': id,
        'title': title,
        'description': description,
        'cover_url': coverUrl,
        'cover_expires_at': coverExpiresAt,
        'season_count': seasonCount,
        'seasons': seasons.map((e) => e.toJson()).toList(),
      };
}

/// BookAdaptation 是一本小说的一部改编作品（阅读器「更多改编」
/// recommend_data_plan source=5 的 show_type=376「关联作品」格
/// video_data 一条）：SeriesID 可直接进短剧详情；ContentType 是
/// 上游 content_type（1004=漫剧、1/7=短剧，见 ContentType 枚举）；
/// Score 是服务端评分原文（如 "8.3"，官方面板作推荐值展示）；
/// PlayCount 是 play_cnt；EpisodeCount 为 0 表示预约/未上线壳。
class BookAdaptation {
  final String seriesId;
  final String title;
  final String cover;
  final int contentType;
  final int episodeCount;
  final String score;
  final int playCount;
  final bool vertical;

  const BookAdaptation({
    this.seriesId = '',
    this.title = '',
    this.cover = '',
    this.contentType = 0,
    this.episodeCount = 0,
    this.score = '',
    this.playCount = 0,
    this.vertical = false,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory BookAdaptation.fromJson(Map<String, dynamic> j) => BookAdaptation(
        seriesId: _asString(j['series_id']),
        title: _asString(j['title']),
        cover: _asString(j['cover']),
        contentType: _asInt(j['content_type']),
        episodeCount: _asInt(j['episode_count']),
        score: _asString(j['score']),
        playCount: _asInt(j['play_count']),
        vertical: _asBool(j['vertical']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'series_id': seriesId,
        'title': title,
        'cover': cover,
        'content_type': contentType,
        'episode_count': episodeCount,
        'score': score,
        'play_count': playCount,
        'vertical': vertical,
      };
}

/// BookDetail 是一本小说的详情本体（bookapi/detail/v1/，2026-12-23
/// 匿名实测 code=0；目录 all_items 的 book_info 同形）。
/// TotalPrice / IsPubPay 只是展示元数据：匿名正文全通实测已证它们
/// 不拦截阅读，不得用作门控或付费墙文案依据。
class BookDetail {
  final String id;
  final String title;
  final String author;
  final String authorId;
  final String authorAvatar;
  final String abstract;
  final String subAbstract;
  final String cover;
  final String detailCover;
  final String category;
  final String completeCategory;
  final List<String> tags;
  final int genre;
  final int genreType;
  final int gender;
  /// CreationStatus / UpdateStatus / Status 原样透传上游状态码
  /// （creation_status / update_status / status），语义随书型而变，
  /// 调用方不要写死枚举文案之外的逻辑。
  final int creationStatus;
  final int updateStatus;
  final int status;
  final int serialCount;
  final int chapterNumber;
  final int wordNumber;
  final int readCount;
  final int readCountAll;
  /// ReadCountText / SubInfo 是上游原文案（如「1680人在读」）。
  final String readCountText;
  final String subInfo;
  final double score;
  final String scoreText;
  /// FirstChapterItemID / LastChapterItemID 是首末章 item_id，
  /// 标题原样（禁止用序号合成「第N章」）。
  final String firstChapterItemId;
  final String firstChapterTitle;
  final String lastChapterItemId;
  final String lastChapterTitle;
  /// LastChapterUpdateTime 是 last_chapter_update_time（Unix 秒）。
  final int lastChapterUpdateTime;
  /// KeepPublishDays / LastPublishTime 是 keep_publish_days /
  /// last_publish_time：官方目录头行「连载至N章 · 连续更新N天」
  /// 的入参（TabCatalogFragment 传 isSerial/lastPublishTime/
  /// keepPublishDays/serialCount，2026-12-26 匿名实测连载书
  /// keep_publish_days=1018、完结书为 0 且无 keep_update_days）。
  /// CreationStatus 语义：0=已完结、1=连载中、4=停更
  /// （BookCreationStatus 枚举），isSerial 含停更与未知值。
  final int keepPublishDays;
  final int lastPublishTime;
  /// RelatedAudioBookID 是 related_audio_book_id（"0"/空 = 无独立
  /// 有声书；真人主播挂在该 id 下，见 ToneInfo）。
  final String relatedAudioBookId;
  final int ttsStatus;
  /// Tones 是 tones 字段拆出的 TTS 音色 id（详情面口径，
  /// 完整音色表走 ToneInfo）。
  final List<int> tones;
  final int totalPrice;
  final bool isPubPay;
  final String publisher;
  final String isbn;
  final List<String> roles;

  const BookDetail({
    this.id = '',
    this.title = '',
    this.author = '',
    this.authorId = '',
    this.authorAvatar = '',
    this.abstract = '',
    this.subAbstract = '',
    this.cover = '',
    this.detailCover = '',
    this.category = '',
    this.completeCategory = '',
    this.tags = const [],
    this.genre = 0,
    this.genreType = 0,
    this.gender = 0,
    this.creationStatus = 0,
    this.updateStatus = 0,
    this.status = 0,
    this.serialCount = 0,
    this.chapterNumber = 0,
    this.wordNumber = 0,
    this.readCount = 0,
    this.readCountAll = 0,
    this.readCountText = '',
    this.subInfo = '',
    this.score = 0.0,
    this.scoreText = '',
    this.firstChapterItemId = '',
    this.firstChapterTitle = '',
    this.lastChapterItemId = '',
    this.lastChapterTitle = '',
    this.lastChapterUpdateTime = 0,
    this.keepPublishDays = 0,
    this.lastPublishTime = 0,
    this.relatedAudioBookId = '',
    this.ttsStatus = 0,
    this.tones = const [],
    this.totalPrice = 0,
    this.isPubPay = false,
    this.publisher = '',
    this.isbn = '',
    this.roles = const [],
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory BookDetail.fromJson(Map<String, dynamic> j) => BookDetail(
        id: _asString(j['id']),
        title: _asString(j['title']),
        author: _asString(j['author']),
        authorId: _asString(j['author_id']),
        authorAvatar: _asString(j['author_avatar']),
        abstract: _asString(j['abstract']),
        subAbstract: _asString(j['sub_abstract']),
        cover: _asString(j['cover']),
        detailCover: _asString(j['detail_cover']),
        category: _asString(j['category']),
        completeCategory: _asString(j['complete_category']),
        tags: _asList(j['tags'], (e) => _asString(e)),
        genre: _asInt(j['genre']),
        genreType: _asInt(j['genre_type']),
        gender: _asInt(j['gender']),
        creationStatus: _asInt(j['creation_status']),
        updateStatus: _asInt(j['update_status']),
        status: _asInt(j['status']),
        serialCount: _asInt(j['serial_count']),
        chapterNumber: _asInt(j['chapter_number']),
        wordNumber: _asInt(j['word_number']),
        readCount: _asInt(j['read_count']),
        readCountAll: _asInt(j['read_count_all']),
        readCountText: _asString(j['read_count_text']),
        subInfo: _asString(j['sub_info']),
        score: _asDouble(j['score']),
        scoreText: _asString(j['score_text']),
        firstChapterItemId: _asString(j['first_chapter_item_id']),
        firstChapterTitle: _asString(j['first_chapter_title']),
        lastChapterItemId: _asString(j['last_chapter_item_id']),
        lastChapterTitle: _asString(j['last_chapter_title']),
        lastChapterUpdateTime: _asInt(j['last_chapter_update_time']),
        keepPublishDays: _asInt(j['keep_publish_days']),
        lastPublishTime: _asInt(j['last_publish_time']),
        relatedAudioBookId: _asString(j['related_audio_book_id']),
        ttsStatus: _asInt(j['tts_status']),
        tones: _asList(j['tones'], (e) => _asInt(e)),
        totalPrice: _asInt(j['total_price']),
        isPubPay: _asBool(j['is_pub_pay']),
        publisher: _asString(j['publisher']),
        isbn: _asString(j['isbn']),
        roles: _asList(j['roles'], (e) => _asString(e)),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'id': id,
        'title': title,
        'author': author,
        'author_id': authorId,
        'author_avatar': authorAvatar,
        'abstract': abstract,
        'sub_abstract': subAbstract,
        'cover': cover,
        'detail_cover': detailCover,
        'category': category,
        'complete_category': completeCategory,
        'tags': tags,
        'genre': genre,
        'genre_type': genreType,
        'gender': gender,
        'creation_status': creationStatus,
        'update_status': updateStatus,
        'status': status,
        'serial_count': serialCount,
        'chapter_number': chapterNumber,
        'word_number': wordNumber,
        'read_count': readCount,
        'read_count_all': readCountAll,
        'read_count_text': readCountText,
        'sub_info': subInfo,
        'score': score,
        'score_text': scoreText,
        'first_chapter_item_id': firstChapterItemId,
        'first_chapter_title': firstChapterTitle,
        'last_chapter_item_id': lastChapterItemId,
        'last_chapter_title': lastChapterTitle,
        'last_chapter_update_time': lastChapterUpdateTime,
        'keep_publish_days': keepPublishDays,
        'last_publish_time': lastPublishTime,
        'related_audio_book_id': relatedAudioBookId,
        'tts_status': ttsStatus,
        'tones': tones,
        'total_price': totalPrice,
        'is_pub_pay': isPubPay,
        'publisher': publisher,
        'isbn': isbn,
        'roles': roles,
      };
}

/// BookDirectory 是 directory/all_items/v1/ 的结果：整本目录一次下发。
/// 带 md5 回传（BookDirectoryOptions）时，命中的段服务端不再下发：
/// ItemListHit 为真时 Chapters 为空、CatalogHit 为真时 Volumes 为空，
/// 调用方应保留本地快照；BookInfo 段实测不命中（计数易变），
/// Book 恒有值。三个 MD5 是本次 field_cache_status 给出的新值，
/// 落盘后下次回传；注意命中段不回 md5（为空），此时保留旧值，
/// 且 item 段 md5 实测在两个值间交替，偶发不命中属正常、
/// 以返回的章节为准刷新快照即可（2026-12-23 实测）。
class BookDirectory {
  final BookDetail? book;
  final List<Chapter> chapters;
  final List<BookVolume> volumes;
  final String bookInfoMd5;
  final String catalogMd5;
  final String itemListMd5;
  final bool bookInfoHit;
  final bool catalogHit;
  final bool itemListHit;

  const BookDirectory({
    this.book,
    this.chapters = const [],
    this.volumes = const [],
    this.bookInfoMd5 = '',
    this.catalogMd5 = '',
    this.itemListMd5 = '',
    this.bookInfoHit = false,
    this.catalogHit = false,
    this.itemListHit = false,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory BookDirectory.fromJson(Map<String, dynamic> j) => BookDirectory(
        book: (j['book'] is Map ? BookDetail.fromJson(_asMap(j['book'])) : null),
        chapters: _asList(j['chapters'], (e) => Chapter.fromJson(_asMap(e))),
        volumes: _asList(j['volumes'], (e) => BookVolume.fromJson(_asMap(e))),
        bookInfoMd5: _asString(j['book_info_md5']),
        catalogMd5: _asString(j['catalog_md5']),
        itemListMd5: _asString(j['item_list_md5']),
        bookInfoHit: _asBool(j['book_info_hit']),
        catalogHit: _asBool(j['catalog_hit']),
        itemListHit: _asBool(j['item_list_hit']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        if (book != null) 'book': book!.toJson(),
        'chapters': chapters.map((e) => e.toJson()).toList(),
        'volumes': volumes.map((e) => e.toJson()).toList(),
        'book_info_md5': bookInfoMd5,
        'catalog_md5': catalogMd5,
        'item_list_md5': itemListMd5,
        'book_info_hit': bookInfoHit,
        'catalog_hit': catalogHit,
        'item_list_hit': itemListHit,
      };
}

/// BookVolume 是目录分卷（catalog_data 一条，出版书有、网文为 null）。
class BookVolume {
  final String catalogId;
  final String title;
  final List<String> itemIds;

  const BookVolume({
    this.catalogId = '',
    this.title = '',
    this.itemIds = const [],
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory BookVolume.fromJson(Map<String, dynamic> j) => BookVolume(
        catalogId: _asString(j['catalog_id']),
        title: _asString(j['title']),
        itemIds: _asList(j['item_ids'], (e) => _asString(e)),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'catalog_id': catalogId,
        'title': title,
        'item_ids': itemIds,
      };
}

/// CategoryPage 是一个分类落地页及其筛选项。
class CategoryPage {
  final String categoryId;
  final String categoryName;
  final String description;
  final List<FilterGroup> filters;
  /// Tabs 是受众标签页（全部、男生、女生），每个 Value 是标签页类型编号；
  /// DefaultTab 是页面打开时所在的标签页类型。
  final List<FilterOption> tabs;
  final int defaultTab;
  final List<SeriesSummary> items;
  final bool hasMore;
  /// NextOffset 是下一页的偏移量，即 LandingOptions.Cursor 的值。
  final int nextOffset;

  const CategoryPage({
    this.categoryId = '',
    this.categoryName = '',
    this.description = '',
    this.filters = const [],
    this.tabs = const [],
    this.defaultTab = 0,
    this.items = const [],
    this.hasMore = false,
    this.nextOffset = 0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory CategoryPage.fromJson(Map<String, dynamic> j) => CategoryPage(
        categoryId: _asString(j['category_id']),
        categoryName: _asString(j['category_name']),
        description: _asString(j['description']),
        filters: _asList(j['filters'], (e) => FilterGroup.fromJson(_asMap(e))),
        tabs: _asList(j['tabs'], (e) => FilterOption.fromJson(_asMap(e))),
        defaultTab: _asInt(j['default_tab']),
        items: _asList(j['items'], (e) => SeriesSummary.fromJson(_asMap(e))),
        hasMore: _asBool(j['has_more']),
        nextOffset: _asInt(j['next_offset']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'category_id': categoryId,
        'category_name': categoryName,
        'description': description,
        'filters': filters.map((e) => e.toJson()).toList(),
        'tabs': tabs.map((e) => e.toJson()).toList(),
        'default_tab': defaultTab,
        'items': items.map((e) => e.toJson()).toList(),
        'has_more': hasMore,
        'next_offset': nextOffset,
      };
}

/// Chapter 是目录里的一章（directory/all_items 的 item_data_list 一条）。
/// Title 原样展示，禁止用列表序号合成「第N章」（书内编号与位置
/// 经常不一致，2026-12-20 探针实证）。
class Chapter {
  final String itemId;
  final String title;
  final String volumeName;
  final int wordNumber;
  /// ContentMD5 / Version 是正文缓存失效键：任一变化才需重拉正文。
  /// Version 同时是段评 idea/list 的 item_version 必填参数
  /// （不带回 101003，2026-12-23 实测）。
  final String contentMd5;
  final String version;
  /// FirstPassTime 是 first_pass_time（Unix 秒）。
  final int firstPassTime;
  final int chapterType;
  /// NeedUnlock 只是信息角标：need_unlock 章匿名正文可读已实证，
  /// 不得据此禁用点击或显示付费墙。
  final bool needUnlock;
  final bool isReview;

  const Chapter({
    this.itemId = '',
    this.title = '',
    this.volumeName = '',
    this.wordNumber = 0,
    this.contentMd5 = '',
    this.version = '',
    this.firstPassTime = 0,
    this.chapterType = 0,
    this.needUnlock = false,
    this.isReview = false,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory Chapter.fromJson(Map<String, dynamic> j) => Chapter(
        itemId: _asString(j['item_id']),
        title: _asString(j['title']),
        volumeName: _asString(j['volume_name']),
        wordNumber: _asInt(j['word_number']),
        contentMd5: _asString(j['content_md5']),
        version: _asString(j['version']),
        firstPassTime: _asInt(j['first_pass_time']),
        chapterType: _asInt(j['chapter_type']),
        needUnlock: _asBool(j['need_unlock']),
        isReview: _asBool(j['is_review']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'item_id': itemId,
        'title': title,
        'volume_name': volumeName,
        'word_number': wordNumber,
        'content_md5': contentMd5,
        'version': version,
        'first_pass_time': firstPassTime,
        'chapter_type': chapterType,
        'need_unlock': needUnlock,
        'is_review': isReview,
      };
}

/// ChapterContent 是一章小说的正文，已经解密并解压。
/// HTML 是服务端给的章节 HTML（<article> 包裹，段落是 <blk> 元素），
/// Paragraphs 是从中按顺序抽出的纯文本段落，供不想解析 HTML 的调用方直接排版。
class ChapterContent {
  final String bookId;
  final String itemId;
  final String title;
  final String html;
  final List<String> paragraphs;
  /// CryptStatus 是 reader/full 的 crypt_status：0 正常加密下发，
  /// 2 表示内容键未注册/绑定失效（正文为 "Invalid"，SDK 已自愈
  /// 重注册重试后才返回成功；成功结果里通常为 0）。
  final int cryptStatus;
  /// CompressStatus 是 compress_status（压缩形态标记，原样透传）。
  final int compressStatus;
  /// FreeParaCount / ParaCount 是 free_para_nums / paragraphs_num：
  /// 免费段数小于总段数是试读截断的防御信号（匿名实测恒相等，
  /// 不得据此预设付费墙文案）。
  final int freeParaCount;
  final int paraCount;
  /// KeyVersion 是 key_version（内容键版本，原样透传）。
  final int keyVersion;
  /// AuthorSpeak 是正文内嵌的作者有话说（author_speak），
  /// 独立端点 ugc/item/author/speak 匿名恒空，只用这份。
  final String authorSpeak;
  /// PrevItemID / NextItemID 是 novel_data 的 pre_item_id /
  /// next_item_id（翻章校验；目录顺序仍以 BookDirectory 为准）。
  final String prevItemId;
  final String nextItemId;
  /// Order / RealChapterOrder 是 novel_data 的 order /
  /// real_chapter_order（书内章节序，非列表位置）。
  final int order;
  final int realChapterOrder;
  final double progressRate;

  const ChapterContent({
    this.bookId = '',
    this.itemId = '',
    this.title = '',
    this.html = '',
    this.paragraphs = const [],
    this.cryptStatus = 0,
    this.compressStatus = 0,
    this.freeParaCount = 0,
    this.paraCount = 0,
    this.keyVersion = 0,
    this.authorSpeak = '',
    this.prevItemId = '',
    this.nextItemId = '',
    this.order = 0,
    this.realChapterOrder = 0,
    this.progressRate = 0.0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory ChapterContent.fromJson(Map<String, dynamic> j) => ChapterContent(
        bookId: _asString(j['book_id']),
        itemId: _asString(j['item_id']),
        title: _asString(j['title']),
        html: _asString(j['html']),
        paragraphs: _asList(j['paragraphs'], (e) => _asString(e)),
        cryptStatus: _asInt(j['crypt_status']),
        compressStatus: _asInt(j['compress_status']),
        freeParaCount: _asInt(j['free_para_count']),
        paraCount: _asInt(j['para_count']),
        keyVersion: _asInt(j['key_version']),
        authorSpeak: _asString(j['author_speak']),
        prevItemId: _asString(j['prev_item_id']),
        nextItemId: _asString(j['next_item_id']),
        order: _asInt(j['order']),
        realChapterOrder: _asInt(j['real_chapter_order']),
        progressRate: _asDouble(j['progress_rate']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'book_id': bookId,
        'item_id': itemId,
        'title': title,
        'html': html,
        'paragraphs': paragraphs,
        'crypt_status': cryptStatus,
        'compress_status': compressStatus,
        'free_para_count': freeParaCount,
        'para_count': paraCount,
        'key_version': keyVersion,
        'author_speak': authorSpeak,
        'prev_item_id': prevItemId,
        'next_item_id': nextItemId,
        'order': order,
        'real_chapter_order': realChapterOrder,
        'progress_rate': progressRate,
      };
}

/// ChapterSummary 是目录「详细（显示摘要）」模式的一章摘要
/// （reader/item_summary/mget/v1/ 的 summary_item_data 一条，
/// 官方 CatalogAigcHelper 以 100 章/批拉取；2026-12-26 匿名实测
/// code=0、每章约 300 字、返回顺序与请求顺序无关、按 ItemID 对齐）。
/// IsReview 为真时官方不展示该摘要（审核中），调用方应同样隐藏。
class ChapterSummary {
  final String itemId;
  final String summary;
  final bool isReview;

  const ChapterSummary({
    this.itemId = '',
    this.summary = '',
    this.isReview = false,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory ChapterSummary.fromJson(Map<String, dynamic> j) => ChapterSummary(
        itemId: _asString(j['item_id']),
        summary: _asString(j['summary']),
        isReview: _asBool(j['is_review']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'item_id': itemId,
        'summary': summary,
        'is_review': isReview,
      };
}

/// CommentImage 是评论/剧评/书评里的一张附图（表情包贴纸或配图，官方
/// SaaSComment 的 image_data）：URL 是列表展示用的缩略图（commentapi
/// 的 image_data_list.image_data[].web_uri，300 宽；小说 ugc 的
/// image_data[].web_uri / image_url[] 同口径），FullURL 是点开看大图
/// 的原图（expand_web_url / expand_image_url[]，缺失时与 URL 相同）。
/// 两者都是带签名的 .heic 链接（有过期时间），Width/Height 是原图
/// 尺寸，服务端给了才填（小说 ugc 实测为 0）。纯贴纸评论正文为空、
/// 只有 Images，调用方不能按 Text 为空丢弃整条。
class CommentImage {
  final String url;
  final String fullUrl;
  final int width;
  final int height;

  const CommentImage({
    this.url = '',
    this.fullUrl = '',
    this.width = 0,
    this.height = 0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory CommentImage.fromJson(Map<String, dynamic> j) => CommentImage(
        url: _asString(j['url']),
        fullUrl: _asString(j['full_url']),
        width: _asInt(j['width']),
        height: _asInt(j['height']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'url': url,
        'full_url': fullUrl,
        'width': width,
        'height': height,
      };
}

/// CommentItem 是评论/弹幕一体流（comment_type 20）里的一条。
/// Text 是正文，OffsetMs 是它在分集时间轴上的毫秒位置（弹幕形态），
/// DiggCount 是点赞数（评论形态按它降序排列）。上游不下发昵称和头像，
/// 只有 UserID；显示名由调用方按需生成（例如「剧友」加 UserID 后 4 位）。
class CommentItem {
  final String text;
  final String userId;
  final int diggCount;
  final int offsetMs;

  const CommentItem({
    this.text = '',
    this.userId = '',
    this.diggCount = 0,
    this.offsetMs = 0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory CommentItem.fromJson(Map<String, dynamic> j) => CommentItem(
        text: _asString(j['text']),
        userId: _asString(j['user_id']),
        diggCount: _asInt(j['digg_count']),
        offsetMs: _asInt(j['offset_ms']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'text': text,
        'user_id': userId,
        'digg_count': diggCount,
        'offset_ms': offsetMs,
      };
}

/// CommentPage 是 comment/list 的一个时间窗口。Cursor 是服务端给出的
/// 同窗口续页游标；NextStartMs 是下一窗口的起始毫秒，调用方把它和
/// Cursor 一起传回 CommentOptions 即可继续翻页。ReportedCount 是
/// 服务端在游标里自报的弹幕总数，匿名身份实际下发的条数可能少于它；
/// 游标里没有这个数时为 0。
class CommentPage {
  final List<CommentItem> items;
  final String cursor;
  final int nextStartMs;
  final bool hasMore;
  final int reportedCount;

  const CommentPage({
    this.items = const [],
    this.cursor = '',
    this.nextStartMs = 0,
    this.hasMore = false,
    this.reportedCount = 0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory CommentPage.fromJson(Map<String, dynamic> j) => CommentPage(
        items: _asList(j['items'], (e) => CommentItem.fromJson(_asMap(e))),
        cursor: _asString(j['cursor']),
        nextStartMs: _asInt(j['next_start_ms']),
        hasMore: _asBool(j['has_more']),
        reportedCount: _asInt(j['reported_count']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'items': items.map((e) => e.toJson()).toList(),
        'cursor': cursor,
        'next_start_ms': nextStartMs,
        'has_more': hasMore,
        'reported_count': reportedCount,
      };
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
class CommentPanelItem {
  final String id;
  final String text;
  final String userId;
  final String nickname;
  final String avatar;
  final int diggCount;
  final int replyCount;
  final int createTimestamp;
  final int offsetMs;
  final String replyToCommentId;
  final String replyToReplyId;
  final String replyToUserId;
  final String replyToNickname;
  /// Images 是附图/表情包贴纸（common.content.image_data_list），
  /// 纯贴纸评论 Text 为空、只有这一项。
  final List<CommentImage> images;

  const CommentPanelItem({
    this.id = '',
    this.text = '',
    this.userId = '',
    this.nickname = '',
    this.avatar = '',
    this.diggCount = 0,
    this.replyCount = 0,
    this.createTimestamp = 0,
    this.offsetMs = 0,
    this.replyToCommentId = '',
    this.replyToReplyId = '',
    this.replyToUserId = '',
    this.replyToNickname = '',
    this.images = const [],
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory CommentPanelItem.fromJson(Map<String, dynamic> j) => CommentPanelItem(
        id: _asString(j['id']),
        text: _asString(j['text']),
        userId: _asString(j['user_id']),
        nickname: _asString(j['nickname']),
        avatar: _asString(j['avatar']),
        diggCount: _asInt(j['digg_count']),
        replyCount: _asInt(j['reply_count']),
        createTimestamp: _asInt(j['create_timestamp']),
        offsetMs: _asInt(j['offset_ms']),
        replyToCommentId: _asString(j['reply_to_comment_id']),
        replyToReplyId: _asString(j['reply_to_reply_id']),
        replyToUserId: _asString(j['reply_to_user_id']),
        replyToNickname: _asString(j['reply_to_nickname']),
        images: _asList(j['images'], (e) => CommentImage.fromJson(_asMap(e))),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'id': id,
        'text': text,
        'user_id': userId,
        'nickname': nickname,
        'avatar': avatar,
        'digg_count': diggCount,
        'reply_count': replyCount,
        'create_timestamp': createTimestamp,
        'offset_ms': offsetMs,
        'reply_to_comment_id': replyToCommentId,
        'reply_to_reply_id': replyToReplyId,
        'reply_to_user_id': replyToUserId,
        'reply_to_nickname': replyToNickname,
        'images': images.map((e) => e.toJson()).toList(),
      };
}

/// CommentPanelPage 是评论面板流的一页。Cursor 传回
/// PanelCommentOptions 继续翻页，HasMore 为假即到底。Total 是
/// need_count 请求回的评论总数，服务端未给时为 0。
class CommentPanelPage {
  final List<CommentPanelItem> items;
  final String cursor;
  final bool hasMore;
  final int total;

  const CommentPanelPage({
    this.items = const [],
    this.cursor = '',
    this.hasMore = false,
    this.total = 0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory CommentPanelPage.fromJson(Map<String, dynamic> j) => CommentPanelPage(
        items: _asList(j['items'], (e) => CommentPanelItem.fromJson(_asMap(e))),
        cursor: _asString(j['cursor']),
        hasMore: _asBool(j['has_more']),
        total: _asInt(j['total']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'items': items.map((e) => e.toJson()).toList(),
        'cursor': cursor,
        'has_more': hasMore,
        'total': total,
      };
}

/// ContentKey 是受保护播放模型的 CENC（cenc-aes-ctr）内容密钥，
/// 由 sdk.ContentKey 还原。
class ContentKey {
  /// Hex 是 16 字节 AES 密钥的小写十六进制形式，
  /// 即 ffmpeg 的 -decryption_key 和播放器的 ClearKey 配置接受的形式。
  final String key;
  /// Version 是播放器在密钥旁读取的方案标记。
  final String version;

  const ContentKey({
    this.key = '',
    this.version = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory ContentKey.fromJson(Map<String, dynamic> j) => ContentKey(
        key: _asString(j['key']),
        version: _asString(j['version']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'key': key,
        'version': version,
      };
}

/// ContentType 是视频的 content_type，
/// 取自 com.dragon.read.rpc.model.VideoContentType。
/// 官方 App 的枚举混用小数值和从 1000 起的一段数值；这里两者都复现。
class ContentType {
  final int value;

  const ContentType(this.value);

  static const unknown = ContentType(0);
  /// 真人短剧
  static const shortSeries = ContentType(1);
  /// 场景剧
  static const scenePlay = ContentType(2);
  /// 专家荐书
  static const expertRecommend = ContentType(3);
  /// PPT 荐书
  static const pptRecommend = ContentType(4);
  /// 电影
  static const movie = ContentType(5);
  /// 电视剧
  static const telePlay = ContentType(6);
  /// 短剧
  static const shortPlay = ContentType(7);
  /// 投放素材
  static const dropMaterial = ContentType(1000);
  /// PUGC
  static const pugc = ContentType(1001);
  /// 虚拍短剧
  static const unrealShortPlay = ContentType(1002);
  /// 合集
  static const album = ContentType(1003);
  /// 漫剧（动态漫）
  static const motionComic = ContentType(1004);

  @override
  bool operator ==(Object other) => other is ContentType && other.value == value;

  @override
  int get hashCode => value.hashCode;

  @override
  String toString() => 'ContentType($value)';
}

/// Danmaku 是一条弹幕。它不带发送者的身份。
class Danmaku {
  final String id;
  final String text;
  /// OffsetMS 是弹幕在分集里出现的时间，单位毫秒。
  final int offsetMs;
  /// CreatedAt 是发送时间。
  final String createdAt;
  /// Likes 是点赞数；PlusOnes 是其他观众跟发 "+1" 的次数。
  final int likes;
  final int plusOnes;

  const Danmaku({
    this.id = '',
    this.text = '',
    this.offsetMs = 0,
    this.createdAt = '',
    this.likes = 0,
    this.plusOnes = 0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory Danmaku.fromJson(Map<String, dynamic> j) => Danmaku(
        id: _asString(j['id']),
        text: _asString(j['text']),
        offsetMs: _asInt(j['offset_ms']),
        createdAt: _asString(j['created_at']),
        likes: _asInt(j['likes']),
        plusOnes: _asInt(j['plus_ones']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'id': id,
        'text': text,
        'offset_ms': offsetMs,
        'created_at': createdAt,
        'likes': likes,
        'plus_ones': plusOnes,
      };
}

/// DanmakuPage 是一集弹幕的一页：服务端按播放时间划出的一段（2026-11-11
/// 实测为 30 秒）。
class DanmakuPage {
  /// Items 按出现时间排序。这一段没有弹幕时为空，但 HasMore 仍可能为真。
  final List<Danmaku> items;
  /// StartMS 和 EndMS 是这一页覆盖的播放时间，单位毫秒。
  final int startMs;
  final int endMs;
  /// Total 是服务端统计的本集弹幕总数，服务端给出时才有（有些设备拿不到）。
  /// 服务端只下发其中精选的一部分，所以它通常远大于能取到的条数。
  final int total;
  final bool hasMore;
  final String cursor;

  const DanmakuPage({
    this.items = const [],
    this.startMs = 0,
    this.endMs = 0,
    this.total = 0,
    this.hasMore = false,
    this.cursor = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory DanmakuPage.fromJson(Map<String, dynamic> j) => DanmakuPage(
        items: _asList(j['items'], (e) => Danmaku.fromJson(_asMap(e))),
        startMs: _asInt(j['start_ms']),
        endMs: _asInt(j['end_ms']),
        total: _asInt(j['total']),
        hasMore: _asBool(j['has_more']),
        cursor: _asString(j['cursor']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'items': items.map((e) => e.toJson()).toList(),
        'start_ms': startMs,
        'end_ms': endMs,
        'total': total,
        'has_more': hasMore,
        'cursor': cursor,
      };
}

/// Device 是匿名身份出示的手机。注册请求体、
/// 每个请求的设备参数和 User-Agent 都描述它，所以一个设备 id 始终对应一个机型。
class Device {
  /// Brand 是 device_brand，也是制造商（"Xiaomi"）；Model 是机型代号，
  /// 作为 device_type、device_model 发送，也写进 User-Agent（"23127PN0CC"）。
  final String brand;
  final String model;
  /// OSVersion 是 Android 版本（"14"），OSAPI 是其 API 级别（34），
  /// Build 是 User-Agent 携带的构建 id（"UKQ1.230804.001"）。
  final String osVersion;
  final int osApi;
  final String build;
  /// Resolution 是 "height*width"，单位是像素；DPI 是屏幕密度，
  /// 单位是每英寸点数。
  final String resolution;
  final int dpi;
  /// Pad 让设备以平板身份出现（dragon_device_type=pad）。
  final bool pad;
  /// Channel 是 App 构建上报的分发渠道（"xiaomi_8662_64" 来自小米应用商店）。
  final String channel;

  const Device({
    this.brand = '',
    this.model = '',
    this.osVersion = '',
    this.osApi = 0,
    this.build = '',
    this.resolution = '',
    this.dpi = 0,
    this.pad = false,
    this.channel = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory Device.fromJson(Map<String, dynamic> j) => Device(
        brand: _asString(j['brand']),
        model: _asString(j['model']),
        osVersion: _asString(j['os_version']),
        osApi: _asInt(j['os_api']),
        build: _asString(j['build']),
        resolution: _asString(j['resolution']),
        dpi: _asInt(j['dpi']),
        pad: _asBool(j['pad']),
        channel: _asString(j['channel']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'brand': brand,
        'model': model,
        'os_version': osVersion,
        'os_api': osApi,
        'build': build,
        'resolution': resolution,
        'dpi': dpi,
        'pad': pad,
        'channel': channel,
      };
}

/// Episode 是一个公开列出的分集。Number 对调用方从 1 开始。
class Episode {
  final String id;
  final String seriesId;
  final int number;
  final String title;
  final int durationMs;
  /// 服务端禁止播放该分集时，Playable 为 false（video_list[].disable_play）。
  final bool playable;
  /// Vertical 标记竖屏画幅的分集。
  final bool vertical;
  /// IsNew 标记本次更新中发布的分集。
  final bool isNew;
  /// CoverURL 是分集剧照；CoverExpiresAt 是它的签名过期时间。
  final String coverUrl;
  final String coverExpiresAt;
  /// ContentType 与 Series.ContentType 是同一枚举。
  final ContentType contentType;
  /// CommentCount 和 DiggCount 是分集的计数。
  final int commentCount;
  final int diggCount;

  const Episode({
    this.id = '',
    this.seriesId = '',
    this.number = 0,
    this.title = '',
    this.durationMs = 0,
    this.playable = false,
    this.vertical = false,
    this.isNew = false,
    this.coverUrl = '',
    this.coverExpiresAt = '',
    this.contentType = const ContentType(0),
    this.commentCount = 0,
    this.diggCount = 0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory Episode.fromJson(Map<String, dynamic> j) => Episode(
        id: _asString(j['id']),
        seriesId: _asString(j['series_id']),
        number: _asInt(j['number']),
        title: _asString(j['title']),
        durationMs: _asInt(j['duration_ms']),
        playable: _asBool(j['playable']),
        vertical: _asBool(j['vertical']),
        isNew: _asBool(j['is_new']),
        coverUrl: _asString(j['cover_url']),
        coverExpiresAt: _asString(j['cover_expires_at']),
        contentType: ContentType(_asInt(j['content_type'])),
        commentCount: _asInt(j['comment_count']),
        diggCount: _asInt(j['digg_count']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'id': id,
        'series_id': seriesId,
        'number': number,
        'title': title,
        'duration_ms': durationMs,
        'playable': playable,
        'vertical': vertical,
        'is_new': isNew,
        'cover_url': coverUrl,
        'cover_expires_at': coverExpiresAt,
        'content_type': contentType.value,
        'comment_count': commentCount,
        'digg_count': diggCount,
      };
}

/// FilterGroup 是一个筛选维度（状态、排序、子分类、篇幅）。
class FilterGroup {
  /// Key 是该组设置的查询参数，例如 sort_by。
  final String key;
  final List<FilterOption> options;

  const FilterGroup({
    this.key = '',
    this.options = const [],
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory FilterGroup.fromJson(Map<String, dynamic> j) => FilterGroup(
        key: _asString(j['key']),
        options: _asList(j['options'], (e) => FilterOption.fromJson(_asMap(e))),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'key': key,
        'options': options.map((e) => e.toJson()).toList(),
      };
}

/// FilterOption 是分类页上的一个可选值。
class FilterOption {
  /// Name 是显示的标签；Value 是查询选中它时发送的值。
  final String name;
  final String value;

  const FilterOption({
    this.name = '',
    this.value = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory FilterOption.fromJson(Map<String, dynamic> j) => FilterOption(
        name: _asString(j['name']),
        value: _asString(j['value']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'name': name,
        'value': value,
      };
}

/// FilterRow 是短剧筛选页的一个选择行。Key 是该行的 select_items 键（genre、
/// category_dim_theme、category_dim_role、category_dim_epoch、sort、gender、
/// online_time、creation_status）；选项的 Value 是查询所选的值。
/// 有哪些行取决于 genre。
class FilterRow {
  final String key;
  final String name;
  final List<FilterOption> options;

  const FilterRow({
    this.key = '',
    this.name = '',
    this.options = const [],
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory FilterRow.fromJson(Map<String, dynamic> j) => FilterRow(
        key: _asString(j['key']),
        name: _asString(j['name']),
        options: _asList(j['options'], (e) => FilterOption.fromJson(_asMap(e))),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'key': key,
        'name': name,
        'options': options.map((e) => e.toJson()).toList(),
      };
}

/// GuessDrama 是 506 里 507 子 cell 的一部短剧。
class GuessDrama {
  final String seriesId;
  final String title;
  /// Cover 是 507 下发的 .heic 封面（带签名的 fqnovelpic 链接，有过期时间）。
  final String cover;
  /// RecText 是服务端原样下发的热度文案，如「7368万热度」，直接展示。
  final String recText;
  final String score;
  /// EpisodeCount 是集数；0 表示待上线（与 content_type=1007 同义）。
  final int episodeCount;
  /// Tags 是 category_schema 拆出的标签，App 取前 3 个展示。
  final List<String> tags;
  /// ContentType 是 507 的内容类型：1 真人剧、1004 漫剧、1007 待上线。
  final int contentType;
  /// Vertical 是竖屏剧：封面高比 3:4；横屏剧封面宽比 4:3。
  final bool vertical;
  /// Upcoming 是待上线（集数为 0 或 content_type=1007）。
  final bool upcoming;
  /// FallbackCover 是批量详情取到的 JPEG 封面：.heic 在真机上解不出来时兜底用。
  final String fallbackCover;

  const GuessDrama({
    this.seriesId = '',
    this.title = '',
    this.cover = '',
    this.recText = '',
    this.score = '',
    this.episodeCount = 0,
    this.tags = const [],
    this.contentType = 0,
    this.vertical = false,
    this.upcoming = false,
    this.fallbackCover = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory GuessDrama.fromJson(Map<String, dynamic> j) => GuessDrama(
        seriesId: _asString(j['series_id']),
        title: _asString(j['title']),
        cover: _asString(j['cover']),
        recText: _asString(j['rec_text']),
        score: _asString(j['score']),
        episodeCount: _asInt(j['episode_count']),
        tags: _asList(j['tags'], (e) => _asString(e)),
        contentType: _asInt(j['content_type']),
        vertical: _asBool(j['vertical']),
        upcoming: _asBool(j['upcoming']),
        fallbackCover: _asString(j['fallback_cover']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'series_id': seriesId,
        'title': title,
        'cover': cover,
        'rec_text': recText,
        'score': score,
        'episode_count': episodeCount,
        'tags': tags,
        'content_type': contentType,
        'vertical': vertical,
        'upcoming': upcoming,
        'fallback_cover': fallbackCover,
      };
}

/// GuessImage 是图文帖的一张配图（img-list 的 datas[] 一项）。
class GuessImage {
  /// URL 是配图地址（datas[].web_url，签名的 .heic）。
  final String url;
  /// FallbackURL 是同一张图的 datas[].web_uri（未签名 TOS 对象键），
  /// .heic 解不出来时兜底用，空表示没有。
  final String fallbackUrl;
  /// Width/Height 是原图尺寸（datas[].width/height，接口给了才填）。
  final int width;
  final int height;

  const GuessImage({
    this.url = '',
    this.fallbackUrl = '',
    this.width = 0,
    this.height = 0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory GuessImage.fromJson(Map<String, dynamic> j) => GuessImage(
        url: _asString(j['url']),
        fallbackUrl: _asString(j['fallback_url']),
        width: _asInt(j['width']),
        height: _asInt(j['height']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'url': url,
        'fallback_url': fallbackUrl,
        'width': width,
        'height': height,
      };
}

/// GuessMember 是帖子里的一部剧。
class GuessMember {
  final String seriesId;
  final String title;
  /// EpisodeCount 是集数。
  final int episodeCount;
  /// Cover 是批量详情取到的封面（JPEG）。
  final String cover;
  /// Heat 是详情里的原始热度分（批量详情给了才填）。
  final int heat;
  /// Category 是分类副标题（批量详情 secondary_infos 中 data_type=3
  /// 的前两项以「·」连接，如「奇幻·系统」）；待上线成员常为空。
  final String category;

  const GuessMember({
    this.seriesId = '',
    this.title = '',
    this.episodeCount = 0,
    this.cover = '',
    this.heat = 0,
    this.category = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory GuessMember.fromJson(Map<String, dynamic> j) => GuessMember(
        seriesId: _asString(j['series_id']),
        title: _asString(j['title']),
        episodeCount: _asInt(j['episode_count']),
        cover: _asString(j['cover']),
        heat: _asInt(j['heat']),
        category: _asString(j['category']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'series_id': seriesId,
        'title': title,
        'episode_count': episodeCount,
        'cover': cover,
        'heat': heat,
        'category': category,
      };
}

/// GuessPost 是 plan 首屏 506 格里的一篇 557 图文帖（post_type=22）：
/// 标题、正文（按 skeleton 顺序）、配图、帖子里的剧。作者、点赞数、
/// 评论数接口里没有，不造假、不展示。504 剧单广场帖（cell/change 展
/// 开的全局池）不再经此返回。
class GuessPost {
  final String postId;
  final String title;
  /// Cover 是帖子的第一张 img-list 配图（.heic），剧单卡的封面就用它。
  final String cover;
  /// FallbackCover 是同一张配图的未签名 bytedance 原图链接（datas[0].web_uri）：
  /// .heic 在真机上解不出来时兜底用，空表示没有。
  final String fallbackCover;
  /// Images 是帖子全部配图，按 img-list 的 datas[] 原序；详情页轮播用。
  /// 实测一篇帖子一个 img-list 素材、datas[] 1–12 张，尺寸在每项的
  /// width/height（素材顶层恒为 0）。Cover/FallbackCover 即 Images[0]。
  final List<GuessImage> images;
  /// Segments 是正文段落，按 skeleton 里的出现顺序：文字段与配图交错。
  /// img-list 在此按 datas[] 展开成逐张 image 段，与 Images 同序。
  final List<GuessSegment> segments;
  /// Members 是帖子里的剧（series_card_id 批量换详情后），按帖子里的出现顺序。
  final List<GuessMember> members;

  const GuessPost({
    this.postId = '',
    this.title = '',
    this.cover = '',
    this.fallbackCover = '',
    this.images = const [],
    this.segments = const [],
    this.members = const [],
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory GuessPost.fromJson(Map<String, dynamic> j) => GuessPost(
        postId: _asString(j['post_id']),
        title: _asString(j['title']),
        cover: _asString(j['cover']),
        fallbackCover: _asString(j['fallback_cover']),
        images: _asList(j['images'], (e) => GuessImage.fromJson(_asMap(e))),
        segments: _asList(j['segments'], (e) => GuessSegment.fromJson(_asMap(e))),
        members: _asList(j['members'], (e) => GuessMember.fromJson(_asMap(e))),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'post_id': postId,
        'title': title,
        'cover': cover,
        'fallback_cover': fallbackCover,
        'images': images.map((e) => e.toJson()).toList(),
        'segments': segments.map((e) => e.toJson()).toList(),
        'members': members.map((e) => e.toJson()).toList(),
      };
}

/// GuessSegment 是帖子正文的一段：文字或配图。
class GuessSegment {
  /// Kind 是段落类型："text" 文字、"image" 配图。
  final String kind;
  /// Parts 是文字段的片段：普通文字与 #话题 交错，话题段橙色显示。
  final List<GuessTextPart> parts;
  /// URL 是配图的地址（img-list 的 web_url，.heic）。
  /// FallbackURL 是同一张配图的未签名原图链接（datas[0].web_uri），.heic 解不出来时兜底用。
  /// Width/Height 是原图尺寸（接口给了才填，供 App 按比例排版）。
  final String url;
  final String fallbackUrl;
  final int width;
  final int height;

  const GuessSegment({
    this.kind = '',
    this.parts = const [],
    this.url = '',
    this.fallbackUrl = '',
    this.width = 0,
    this.height = 0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory GuessSegment.fromJson(Map<String, dynamic> j) => GuessSegment(
        kind: _asString(j['kind']),
        parts: _asList(j['parts'], (e) => GuessTextPart.fromJson(_asMap(e))),
        url: _asString(j['url']),
        fallbackUrl: _asString(j['fallback_url']),
        width: _asInt(j['width']),
        height: _asInt(j['height']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'kind': kind,
        'parts': parts.map((e) => e.toJson()).toList(),
        'url': url,
        'fallback_url': fallbackUrl,
        'width': width,
        'height': height,
      };
}

/// GuessTextPart 是文字段里的一个片段。
class GuessTextPart {
  final String text;
  /// Topic 是 #话题：橙色显示，v1 不做点开动作。
  final bool topic;

  const GuessTextPart({
    this.text = '',
    this.topic = false,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory GuessTextPart.fromJson(Map<String, dynamic> j) => GuessTextPart(
        text: _asString(j['text']),
        topic: _asBool(j['topic']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'text': text,
        'topic': topic,
      };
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
class GuessYouLike {
  final List<GuessDrama> dramas;
  final List<GuessPost> posts;
  /// HasMore 是本轮之后服务端是否还有续拉内容（cell/change 的
  /// has_more；首轮 plan 格 has_more=false 但扩池续拉仍有内容时
  /// 也为 true）。App 以它判耗尽，不能只看本轮有没有新短剧：
  /// offset 前进的轮次可能整轮是已见/帖子，0 新不等于池尽。
  final bool hasMore;
  /// Order 是首轮混排顺序（见上）；续拉轮次为空。
  final List<String> order;

  const GuessYouLike({
    this.dramas = const [],
    this.posts = const [],
    this.hasMore = false,
    this.order = const [],
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory GuessYouLike.fromJson(Map<String, dynamic> j) => GuessYouLike(
        dramas: _asList(j['dramas'], (e) => GuessDrama.fromJson(_asMap(e))),
        posts: _asList(j['posts'], (e) => GuessPost.fromJson(_asMap(e))),
        hasMore: _asBool(j['has_more']),
        order: _asList(j['order'], (e) => _asString(e)),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'dramas': dramas.map((e) => e.toJson()).toList(),
        'posts': posts.map((e) => e.toJson()).toList(),
        'has_more': hasMore,
        'order': order,
      };
}

/// HotBoard 是一个热榜。作品榜（短剧热搜榜、漫剧热搜榜、短剧新剧榜）填充 Items；
/// 热点话题榜填充 Topics。出现哪些榜单因调用而异。
class HotBoard {
  final String name;
  final List<HotItem> items;
  final List<HotTopic> topics;

  const HotBoard({
    this.name = '',
    this.items = const [],
    this.topics = const [],
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory HotBoard.fromJson(Map<String, dynamic> j) => HotBoard(
        name: _asString(j['name']),
        items: _asList(j['items'], (e) => HotItem.fromJson(_asMap(e))),
        topics: _asList(j['topics'], (e) => HotTopic.fromJson(_asMap(e))),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'name': name,
        'items': items.map((e) => e.toJson()).toList(),
        'topics': topics.map((e) => e.toJson()).toList(),
      };
}

/// HotItem 是热榜上的一部作品，按榜单顺序排列。
class HotItem {
  /// Position 是在榜单上的名次，从 1 开始。
  final int position;
  final String seriesId;
  final String title;
  final String coverUrl;
  final String coverExpiresAt;
  final int episodeCount;
  final ContentType contentType;
  /// SearchScore 是榜单自己的数值（"355万热搜值"，有时带 "·第1季"）；
  /// Heat 是作品的总热度（"4102万热度"）。
  final String searchScore;
  final String heat;
  /// Tag 是角标，例如新剧。
  final String tag;

  const HotItem({
    this.position = 0,
    this.seriesId = '',
    this.title = '',
    this.coverUrl = '',
    this.coverExpiresAt = '',
    this.episodeCount = 0,
    this.contentType = const ContentType(0),
    this.searchScore = '',
    this.heat = '',
    this.tag = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory HotItem.fromJson(Map<String, dynamic> j) => HotItem(
        position: _asInt(j['position']),
        seriesId: _asString(j['series_id']),
        title: _asString(j['title']),
        coverUrl: _asString(j['cover_url']),
        coverExpiresAt: _asString(j['cover_expires_at']),
        episodeCount: _asInt(j['episode_count']),
        contentType: ContentType(_asInt(j['content_type'])),
        searchScore: _asString(j['search_score']),
        heat: _asString(j['heat']),
        tag: _asString(j['tag']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'position': position,
        'series_id': seriesId,
        'title': title,
        'cover_url': coverUrl,
        'cover_expires_at': coverExpiresAt,
        'episode_count': episodeCount,
        'content_type': contentType.value,
        'search_score': searchScore,
        'heat': heat,
        'tag': tag,
      };
}

/// HotSearch 是查询前的搜索页：猜你想搜一行，以及其下的热榜。
class HotSearch {
  final List<HotItem> guesses;
  final List<HotBoard> boards;

  const HotSearch({
    this.guesses = const [],
    this.boards = const [],
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory HotSearch.fromJson(Map<String, dynamic> j) => HotSearch(
        guesses: _asList(j['guesses'], (e) => HotItem.fromJson(_asMap(e))),
        boards: _asList(j['boards'], (e) => HotBoard.fromJson(_asMap(e))),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'guesses': guesses.map((e) => e.toJson()).toList(),
        'boards': boards.map((e) => e.toJson()).toList(),
      };
}

/// HotTopic 是热点话题榜的一项。Query 是它打开的搜索。
class HotTopic {
  final String id;
  final String title;
  final String query;
  final String heat;

  const HotTopic({
    this.id = '',
    this.title = '',
    this.query = '',
    this.heat = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory HotTopic.fromJson(Map<String, dynamic> j) => HotTopic(
        id: _asString(j['id']),
        title: _asString(j['title']),
        query: _asString(j['query']),
        heat: _asString(j['heat']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'id': id,
        'title': title,
        'query': query,
        'heat': heat,
      };
}

/// InfoKind 是 secondary_infos[].data_type，
/// 取自 com.dragon.read.rpc.model.SecondaryInfoDataType。
class InfoKind {
  final int value;

  const InfoKind(this.value);

  /// InfoSeasonOrder 是 "第 N 季" 那一行（实测值为 0）。
  static const seasonOrder = InfoKind(0);
  /// InfoRecommendReason 是推荐理由。
  static const recommendReason = InfoKind(1);
  /// InfoRankScore 是榜单名次。
  static const rankScore = InfoKind(2);
  /// InfoCategory 是分类标签，例如 "末世"（实测值为 3）。
  static const category = InfoKind(3);
  /// InfoScore 是用户评分。
  static const score = InfoKind(4);
  /// InfoAuthorName 是作者名。
  static const authorName = InfoKind(8);
  /// InfoTags 是标签列表。
  static const tags = InfoKind(9);
  /// InfoCreationStatus 是连载中或已完结的说明。
  static const creationStatus = InfoKind(11);
  /// InfoTwoActors 是演员行 "演员·A B"（实测值为 33）。
  static const twoActors = InfoKind(33);
  /// InfoPlotTag 是剧情标签。
  static const plotTag = InfoKind(40);

  @override
  bool operator ==(Object other) => other is InfoKind && other.value == value;

  @override
  int get hashCode => value.hashCode;

  @override
  String toString() => 'InfoKind($value)';
}

/// InfoRow 是 secondary_infos 的一项：详情页上带标签的一行。
class InfoRow {
  final InfoKind kind;
  final String text;
  /// Schema 是该行打开的应用内链接（如果有）。
  final String schema;

  const InfoRow({
    this.kind = const InfoKind(0),
    this.text = '',
    this.schema = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory InfoRow.fromJson(Map<String, dynamic> j) => InfoRow(
        kind: InfoKind(_asInt(j['kind'])),
        text: _asString(j['text']),
        schema: _asString(j['schema']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'kind': kind.value,
        'text': text,
        'schema': schema,
      };
}

/// NewRelease 是上新日历中的一部作品：已上线（Online），
/// 或已预告在 PublishAt 上线。
class NewRelease {
  final String seriesId;
  final String title;
  final String description;
  final String coverUrl;
  final String coverExpiresAt;
  final int episodeCount;
  /// 作品已上线时 Online 为 true；PublishAt 是预告作品的上线时间。
  final bool online;
  final String publishAt;
  final List<String> categories;
  /// 已上线的作品 Heat 形如 "378万热度"，预告作品形如 "159.7万人预约"；
  /// Note 是预告文案（"预计10月26日上线"）。
  final String heat;
  final String note;
  /// Platform 是上游 video_platform：0=小说/有声书，1/2/3/4/5/1024=视频；
  /// 只有带 subscribe_data 的条目才有值，无该行时为 -1（未知）。
  final int platform;
  /// ContentType 是上游 content_type：1=真人短剧，1004=漫剧。
  final int contentType;
  /// BookExist 表示该条目同时存在书籍形态（多为有声书/小说信号）。
  final bool bookExist;

  const NewRelease({
    this.seriesId = '',
    this.title = '',
    this.description = '',
    this.coverUrl = '',
    this.coverExpiresAt = '',
    this.episodeCount = 0,
    this.online = false,
    this.publishAt = '',
    this.categories = const [],
    this.heat = '',
    this.note = '',
    this.platform = 0,
    this.contentType = 0,
    this.bookExist = false,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory NewRelease.fromJson(Map<String, dynamic> j) => NewRelease(
        seriesId: _asString(j['series_id']),
        title: _asString(j['title']),
        description: _asString(j['description']),
        coverUrl: _asString(j['cover_url']),
        coverExpiresAt: _asString(j['cover_expires_at']),
        episodeCount: _asInt(j['episode_count']),
        online: _asBool(j['online']),
        publishAt: _asString(j['publish_at']),
        categories: _asList(j['categories'], (e) => _asString(e)),
        heat: _asString(j['heat']),
        note: _asString(j['note']),
        platform: _asInt(j['platform']),
        contentType: _asInt(j['content_type']),
        bookExist: _asBool(j['book_exist']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'series_id': seriesId,
        'title': title,
        'description': description,
        'cover_url': coverUrl,
        'cover_expires_at': coverExpiresAt,
        'episode_count': episodeCount,
        'online': online,
        'publish_at': publishAt,
        'categories': categories,
        'heat': heat,
        'note': note,
        'platform': platform,
        'content_type': contentType,
        'book_exist': bookExist,
      };
}

/// NewReleasePage 是上新日历中的一天。
class NewReleasePage {
  /// Date 是本次返回的日期（YYYYMMDD）；Dates 是日历提供的日期，
  /// 即今天前后各一周。
  final String date;
  final List<String> dates;
  final List<NewRelease> items;
  final bool hasMore;
  final String cursor;

  const NewReleasePage({
    this.date = '',
    this.dates = const [],
    this.items = const [],
    this.hasMore = false,
    this.cursor = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory NewReleasePage.fromJson(Map<String, dynamic> j) => NewReleasePage(
        date: _asString(j['date']),
        dates: _asList(j['dates'], (e) => _asString(e)),
        items: _asList(j['items'], (e) => NewRelease.fromJson(_asMap(e))),
        hasMore: _asBool(j['has_more']),
        cursor: _asString(j['cursor']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'date': date,
        'dates': dates,
        'items': items.map((e) => e.toJson()).toList(),
        'has_more': hasMore,
        'cursor': cursor,
      };
}

/// Novel 是短剧改编自的小说。
class Novel {
  final String bookId;
  /// Title 是小说本身的名称；ShortTitle 是它与短剧共用的名称。
  final String title;
  final String shortTitle;
  final NovelStatus status;
  final List<String> tags;
  final int reads;
  final String coverUrl;
  final String coverExpiresAt;
  /// ShowAtEpisode 是播放器推荐该小说时所在的集数。
  final int showAtEpisode;

  const Novel({
    this.bookId = '',
    this.title = '',
    this.shortTitle = '',
    this.status = const NovelStatus(0),
    this.tags = const [],
    this.reads = 0,
    this.coverUrl = '',
    this.coverExpiresAt = '',
    this.showAtEpisode = 0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory Novel.fromJson(Map<String, dynamic> j) => Novel(
        bookId: _asString(j['book_id']),
        title: _asString(j['title']),
        shortTitle: _asString(j['short_title']),
        status: NovelStatus(_asInt(j['status'])),
        tags: _asList(j['tags'], (e) => _asString(e)),
        reads: _asInt(j['reads']),
        coverUrl: _asString(j['cover_url']),
        coverExpiresAt: _asString(j['cover_expires_at']),
        showAtEpisode: _asInt(j['show_at_episode']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'book_id': bookId,
        'title': title,
        'short_title': shortTitle,
        'status': status.value,
        'tags': tags,
        'reads': reads,
        'cover_url': coverUrl,
        'cover_expires_at': coverExpiresAt,
        'show_at_episode': showAtEpisode,
      };
}

/// NovelComment 是小说书评/章评一条（ugc/novel_comment/{book,item}/v1/，
/// 2026-12-20 + 2026-12-23 匿名实测 code=0）。与短剧剧评
/// （SeriesReviews，commentapi 体系）是两套，勿混计数口径。
class NovelComment {
  final String id;
  final String groupId;
  final String bookId;
  final String itemId;
  final String text;
  final double score;
  final int diggCount;
  final int replyCount;
  final int createTimestamp;
  final String userId;
  final String userName;
  final String userAvatar;
  final int level;
  final int serviceId;
  final List<NovelCommentReply> replies;
  /// Images 是附图/表情包贴纸（条目顶层 image_data，另有平行的
  /// image_url/expand_image_url 数组，2026-12-25 样本实测）。
  final List<CommentImage> images;

  const NovelComment({
    this.id = '',
    this.groupId = '',
    this.bookId = '',
    this.itemId = '',
    this.text = '',
    this.score = 0.0,
    this.diggCount = 0,
    this.replyCount = 0,
    this.createTimestamp = 0,
    this.userId = '',
    this.userName = '',
    this.userAvatar = '',
    this.level = 0,
    this.serviceId = 0,
    this.replies = const [],
    this.images = const [],
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory NovelComment.fromJson(Map<String, dynamic> j) => NovelComment(
        id: _asString(j['id']),
        groupId: _asString(j['group_id']),
        bookId: _asString(j['book_id']),
        itemId: _asString(j['item_id']),
        text: _asString(j['text']),
        score: _asDouble(j['score']),
        diggCount: _asInt(j['digg_count']),
        replyCount: _asInt(j['reply_count']),
        createTimestamp: _asInt(j['create_timestamp']),
        userId: _asString(j['user_id']),
        userName: _asString(j['user_name']),
        userAvatar: _asString(j['user_avatar']),
        level: _asInt(j['level']),
        serviceId: _asInt(j['service_id']),
        replies: _asList(j['replies'], (e) => NovelCommentReply.fromJson(_asMap(e))),
        images: _asList(j['images'], (e) => CommentImage.fromJson(_asMap(e))),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'id': id,
        'group_id': groupId,
        'book_id': bookId,
        'item_id': itemId,
        'text': text,
        'score': score,
        'digg_count': diggCount,
        'reply_count': replyCount,
        'create_timestamp': createTimestamp,
        'user_id': userId,
        'user_name': userName,
        'user_avatar': userAvatar,
        'level': level,
        'service_id': serviceId,
        'replies': replies.map((e) => e.toJson()).toList(),
        'images': images.map((e) => e.toJson()).toList(),
      };
}

/// NovelCommentPage 是书评/章评一页。翻页把 NextOffset 填回
/// NovelCommentOptions.Offset；HasMore 为假即到底。ScoreCount /
/// Context 只在书评首页有（score_cnt 与平台原文案）。
class NovelCommentPage {
  final List<NovelComment> items;
  final int total;
  final int scoreCount;
  final bool hasMore;
  final int nextOffset;
  final String context;

  const NovelCommentPage({
    this.items = const [],
    this.total = 0,
    this.scoreCount = 0,
    this.hasMore = false,
    this.nextOffset = 0,
    this.context = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory NovelCommentPage.fromJson(Map<String, dynamic> j) => NovelCommentPage(
        items: _asList(j['items'], (e) => NovelComment.fromJson(_asMap(e))),
        total: _asInt(j['total']),
        scoreCount: _asInt(j['score_count']),
        hasMore: _asBool(j['has_more']),
        nextOffset: _asInt(j['next_offset']),
        context: _asString(j['context']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'items': items.map((e) => e.toJson()).toList(),
        'total': total,
        'score_count': scoreCount,
        'has_more': hasMore,
        'next_offset': nextOffset,
        'context': context,
      };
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
class NovelCommentReply {
  final String id;
  final String text;
  final int diggCount;
  final int replyCount;
  final int createTimestamp;
  final String userId;
  final String userName;
  final String userAvatar;
  final int level;
  final int serviceId;
  final String replyToCommentId;
  final String replyToReplyId;
  final List<NovelCommentReply> subReplies;
  /// Images 是附图/表情包贴纸（条目顶层 image_data/image_url），
  /// 纯贴纸回复 Text 为空、只有这一项。
  final List<CommentImage> images;

  const NovelCommentReply({
    this.id = '',
    this.text = '',
    this.diggCount = 0,
    this.replyCount = 0,
    this.createTimestamp = 0,
    this.userId = '',
    this.userName = '',
    this.userAvatar = '',
    this.level = 0,
    this.serviceId = 0,
    this.replyToCommentId = '',
    this.replyToReplyId = '',
    this.subReplies = const [],
    this.images = const [],
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory NovelCommentReply.fromJson(Map<String, dynamic> j) => NovelCommentReply(
        id: _asString(j['id']),
        text: _asString(j['text']),
        diggCount: _asInt(j['digg_count']),
        replyCount: _asInt(j['reply_count']),
        createTimestamp: _asInt(j['create_timestamp']),
        userId: _asString(j['user_id']),
        userName: _asString(j['user_name']),
        userAvatar: _asString(j['user_avatar']),
        level: _asInt(j['level']),
        serviceId: _asInt(j['service_id']),
        replyToCommentId: _asString(j['reply_to_comment_id']),
        replyToReplyId: _asString(j['reply_to_reply_id']),
        subReplies: _asList(j['sub_replies'], (e) => NovelCommentReply.fromJson(_asMap(e))),
        images: _asList(j['images'], (e) => CommentImage.fromJson(_asMap(e))),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'id': id,
        'text': text,
        'digg_count': diggCount,
        'reply_count': replyCount,
        'create_timestamp': createTimestamp,
        'user_id': userId,
        'user_name': userName,
        'user_avatar': userAvatar,
        'level': level,
        'service_id': serviceId,
        'reply_to_comment_id': replyToCommentId,
        'reply_to_reply_id': replyToReplyId,
        'sub_replies': subReplies.map((e) => e.toJson()).toList(),
        'images': images.map((e) => e.toJson()).toList(),
      };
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
class NovelReplyPage {
  final List<NovelCommentReply> items;
  final int total;
  final bool hasMore;
  final int nextOffset;

  const NovelReplyPage({
    this.items = const [],
    this.total = 0,
    this.hasMore = false,
    this.nextOffset = 0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory NovelReplyPage.fromJson(Map<String, dynamic> j) => NovelReplyPage(
        items: _asList(j['items'], (e) => NovelCommentReply.fromJson(_asMap(e))),
        total: _asInt(j['total']),
        hasMore: _asBool(j['has_more']),
        nextOffset: _asInt(j['next_offset']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'items': items.map((e) => e.toJson()).toList(),
        'total': total,
        'has_more': hasMore,
        'next_offset': nextOffset,
      };
}

/// NovelStatus 是客户端的 NovelCreationStatus；未给出时为 -1。
class NovelStatus {
  final int value;

  const NovelStatus(this.value);

  /// 已完结
  static const finished = NovelStatus(0);
  /// 连载中
  static const ongoing = NovelStatus(1);
  /// 今日更新
  static const updatedToday = NovelStatus(3);

  @override
  bool operator ==(Object other) => other is NovelStatus && other.value == value;

  @override
  int get hashCode => value.hashCode;

  @override
  String toString() => 'NovelStatus($value)';
}

/// PayType 是 pay_info.pay_type，取自 com.dragon.read.rpc.model.VideoPayType。
class PayType {
  final int value;

  const PayType(this.value);

  /// PayFree 表示无需账号即可观看。
  static const free = PayType(0);
  /// PayVip 表示需要订阅。
  static const vip = PayType(1);
  /// PaySingle 表示需要单次购买。
  static const single = PayType(2);

  @override
  bool operator ==(Object other) => other is PayType && other.value == value;

  @override
  int get hashCode => value.hashCode;

  @override
  String toString() => 'PayType($value)';
}

/// Person 是演员或角色的主页。
class Person {
  final String userId;
  final String name;
  final String description;
  final String avatarUrl;
  /// Tags 是主页上的头衔（"女演员"、"虚拟人物"）；
  /// Labels 是名字下方的小徽标（"水瓶座"）。
  final List<String> tags;
  final List<String> labels;
  /// Followers 是粉丝数；Likes 是获赞数。
  final int followers;
  final int likes;

  const Person({
    this.userId = '',
    this.name = '',
    this.description = '',
    this.avatarUrl = '',
    this.tags = const [],
    this.labels = const [],
    this.followers = 0,
    this.likes = 0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory Person.fromJson(Map<String, dynamic> j) => Person(
        userId: _asString(j['user_id']),
        name: _asString(j['name']),
        description: _asString(j['description']),
        avatarUrl: _asString(j['avatar_url']),
        tags: _asList(j['tags'], (e) => _asString(e)),
        labels: _asList(j['labels'], (e) => _asString(e)),
        followers: _asInt(j['followers']),
        likes: _asInt(j['likes']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'user_id': userId,
        'name': name,
        'description': description,
        'avatar_url': avatarUrl,
        'tags': tags,
        'labels': labels,
        'followers': followers,
        'likes': likes,
      };
}

/// PlatformType 是 video_platform，
/// 取自 com.dragon.read.rpc.model.VideoPlatformType。
class PlatformType {
  final int value;

  const PlatformType(this.value);

  /// 未知；有声书带此值
  static const unknown = PlatformType(0);
  /// 抖音
  static const douyin = PlatformType(1);
  /// UGC 视频
  static const ugcVideo = PlatformType(2);
  /// 站外与自制短剧
  static const outer = PlatformType(3);
  /// 西瓜视频，电影来自这里
  static const xigua = PlatformType(4);
  /// Chameleon
  static const chameleon = PlatformType(5);
  /// 混合来源
  static const mixed = PlatformType(1024);

  @override
  bool operator ==(Object other) => other is PlatformType && other.value == value;

  @override
  int get hashCode => value.hashCode;

  @override
  String toString() => 'PlatformType($value)';
}

/// Playback 是一个已解析的匿名媒体模型。它描述服务端提供的内容，
/// 从不携带解密密钥或许可证材料。
class Playback {
  final String episodeId;
  /// VideoID 是分集背后的媒体 id。
  final String videoId;
  /// MediaType 是服务端的媒体类型，例如 "video"。
  final String mediaType;
  final int durationSeconds;
  /// ExpiresAt 是流 URL 失效的时间，单位是 unix 秒。
  final int expiresAt;
  /// Protected 标记加密的分集；参见 Stream.Protected。
  final bool protected;
  final List<VideoStream> streams;
  /// AudioURL 是分段（DASH）作品（如长片电影）的独立音轨。
  /// 单文件的表示形式留空。
  final String audioUrl;

  const Playback({
    this.episodeId = '',
    this.videoId = '',
    this.mediaType = '',
    this.durationSeconds = 0,
    this.expiresAt = 0,
    this.protected = false,
    this.streams = const [],
    this.audioUrl = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory Playback.fromJson(Map<String, dynamic> j) => Playback(
        episodeId: _asString(j['episode_id']),
        videoId: _asString(j['video_id']),
        mediaType: _asString(j['media_type']),
        durationSeconds: _asInt(j['duration_seconds']),
        expiresAt: _asInt(j['expires_at']),
        protected: _asBool(j['protected']),
        streams: _asList(j['streams'], (e) => VideoStream.fromJson(_asMap(e))),
        audioUrl: _asString(j['audio_url']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'episode_id': episodeId,
        'video_id': videoId,
        'media_type': mediaType,
        'duration_seconds': durationSeconds,
        'expires_at': expiresAt,
        'protected': protected,
        'streams': streams.map((e) => e.toJson()).toList(),
        'audio_url': audioUrl,
      };
}

/// RankBoard 是某个榜单内容下的一个榜（推荐榜、热播榜……）。
class RankBoard {
  final String id;
  final String name;
  final bool selected;

  const RankBoard({
    this.id = '',
    this.name = '',
    this.selected = false,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory RankBoard.fromJson(Map<String, dynamic> j) => RankBoard(
        id: _asString(j['id']),
        name: _asString(j['name']),
        selected: _asBool(j['selected']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'id': id,
        'name': name,
        'selected': selected,
      };
}

/// RankChange 是榜单行的变动（客户端中的 RankChangeType）。
class RankChange {
  final RankChangeKind kind;
  /// Places 是该行变动的位数；新上榜或不变的行为 0。
  final int places;

  const RankChange({
    this.kind = const RankChangeKind(0),
    this.places = 0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory RankChange.fromJson(Map<String, dynamic> j) => RankChange(
        kind: RankChangeKind(_asInt(j['kind'])),
        places: _asInt(j['places']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'kind': kind.value,
        'places': places,
      };
}

/// RankChangeKind 的取值即客户端的 RankChangeType。
class RankChangeKind {
  final int value;

  const RankChangeKind(this.value);

  /// 新上榜
  static const newValue = RankChangeKind(0);
  /// 上升 RankChange.Places 位
  static const up = RankChangeKind(1);
  /// 下降 RankChange.Places 位
  static const down = RankChangeKind(2);
  /// 名次不变
  static const unchanged = RankChangeKind(3);

  @override
  bool operator ==(Object other) => other is RankChangeKind && other.value == value;

  @override
  int get hashCode => value.hashCode;

  @override
  String toString() => 'RankChangeKind($value)';
}

/// RankContent 是短剧榜单页的一个内容
/// （全部、真人剧、漫剧、AI剧、系列剧、演员），带有自己的各个榜。
class RankContent {
  final String id;
  final String name;
  final bool selected;
  final List<RankBoard> boards;

  const RankContent({
    this.id = '',
    this.name = '',
    this.selected = false,
    this.boards = const [],
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory RankContent.fromJson(Map<String, dynamic> j) => RankContent(
        id: _asString(j['id']),
        name: _asString(j['name']),
        selected: _asBool(j['selected']),
        boards: _asList(j['boards'], (e) => RankBoard.fromJson(_asMap(e))),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'id': id,
        'name': name,
        'selected': selected,
        'boards': boards.map((e) => e.toJson()).toList(),
      };
}

/// RankItem 是榜单的一行。
class RankItem {
  /// Rank 是服务端给该行的名次（参见 Position）。
  final int rank;
  /// Votes 和 Kind 用于活动榜单行：分别是票数和服务端的条目类型，原样透传。
  final int votes;
  final int kind;
  /// Actor 在书籍榜单上是作者，在活动榜单或短剧演员榜上是演员名。
  final String actor;
  final String seriesId;
  final String title;
  final String coverUrl;
  /// Score 是显示的热度（"2550万热度"、"998万推荐"、"平台推荐"）。
  final String score;
  /// EpisodeCount 由短剧榜单填充。
  final int episodeCount;
  /// Position 是该行在短剧榜单页上的名次，从 1 开始。Rank 是服务端自己的编号，
  /// 在推广行前后会重复，在推荐榜上是个性化的。
  final int position;
  /// Promoted 标记服务端插入短剧榜单的行：它显示 "平台推荐" 而非热度，
  /// 名次照抄下一行（实测）。
  final bool promoted;
  /// ActorID、AvatarURL、Intro 和 Details 用于短剧榜单的演员行，
  /// 该行的 Actor 是名字，Score 是人气。Intro 列出作品；
  /// Details 存放 "67部作品" 这样的行。
  final String actorId;
  /// UserID 是演员的账号，即 ActorProfile 和 ActorWorks 接受的 id。
  final String userId;
  final String avatarUrl;
  final String intro;
  final List<String> details;
  /// Change 是该行相对上一期榜单的变动（如果有）。
  final RankChange? change;
  /// Description 是简介（video_desc），短剧榜单行可用时填充。
  final String description;
  /// Rating 是评分原文（如 "8.4"），来自 video_data.score。
  final String rating;
  /// HeatText 是热度文案（如 "4386万热度"），来自 secondary_info_list。
  final String heatText;
  /// Category 是主分类名（如 "剧情"），来自 sub_title_list 中 data_type=3 的项。
  final String category;
  /// Actors 是主演名（sub_title_list 中 data_type=23 的项，多个以 " / " 连接）。
  final String actors;
  /// TagText 是角标文案（如 "新剧"），来自 tag_info.text。
  final String tagText;

  const RankItem({
    this.rank = 0,
    this.votes = 0,
    this.kind = 0,
    this.actor = '',
    this.seriesId = '',
    this.title = '',
    this.coverUrl = '',
    this.score = '',
    this.episodeCount = 0,
    this.position = 0,
    this.promoted = false,
    this.actorId = '',
    this.userId = '',
    this.avatarUrl = '',
    this.intro = '',
    this.details = const [],
    this.change,
    this.description = '',
    this.rating = '',
    this.heatText = '',
    this.category = '',
    this.actors = '',
    this.tagText = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory RankItem.fromJson(Map<String, dynamic> j) => RankItem(
        rank: _asInt(j['rank']),
        votes: _asInt(j['votes']),
        kind: _asInt(j['kind']),
        actor: _asString(j['actor']),
        seriesId: _asString(j['series_id']),
        title: _asString(j['title']),
        coverUrl: _asString(j['cover_url']),
        score: _asString(j['score']),
        episodeCount: _asInt(j['episode_count']),
        position: _asInt(j['position']),
        promoted: _asBool(j['promoted']),
        actorId: _asString(j['actor_id']),
        userId: _asString(j['user_id']),
        avatarUrl: _asString(j['avatar_url']),
        intro: _asString(j['intro']),
        details: _asList(j['details'], (e) => _asString(e)),
        change: (j['change'] is Map ? RankChange.fromJson(_asMap(j['change'])) : null),
        description: _asString(j['description']),
        rating: _asString(j['rating']),
        heatText: _asString(j['heat_text']),
        category: _asString(j['category']),
        actors: _asString(j['actors']),
        tagText: _asString(j['tag_text']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'rank': rank,
        'votes': votes,
        'kind': kind,
        'actor': actor,
        'series_id': seriesId,
        'title': title,
        'cover_url': coverUrl,
        'score': score,
        'episode_count': episodeCount,
        'position': position,
        'promoted': promoted,
        'actor_id': actorId,
        'user_id': userId,
        'avatar_url': avatarUrl,
        'intro': intro,
        'details': details,
        if (change != null) 'change': change!.toJson(),
        'description': description,
        'rating': rating,
        'heat_text': heatText,
        'category': category,
        'actors': actors,
        'tag_text': tagText,
      };
}

/// RankList 是活动的一个榜单频道。
class RankList {
  final String id;
  final String name;
  /// Type 和 Size 是服务端的榜单类型和长度，原样透传。
  final int type;
  final int size;

  const RankList({
    this.id = '',
    this.name = '',
    this.type = 0,
    this.size = 0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory RankList.fromJson(Map<String, dynamic> j) => RankList(
        id: _asString(j['id']),
        name: _asString(j['name']),
        type: _asInt(j['type']),
        size: _asInt(j['size']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'id': id,
        'name': name,
        'type': type,
        'size': size,
      };
}

/// Ranking 是一个活动榜单页。
class Ranking {
  final String listName;
  /// Lists 是该活动的其他榜单频道。
  final List<RankList> lists;
  final List<RankItem> items;
  final bool hasMore;
  /// NextOffset 用于续取列表（RankRows 把它当作 offset）；
  /// SessionID 是服务端上报的分页会话。
  final int nextOffset;
  /// ActivityStage 和 CanVote 是服务端上报的活动状态。
  final int activityStage;
  final bool canVote;
  final String sessionId;

  const Ranking({
    this.listName = '',
    this.lists = const [],
    this.items = const [],
    this.hasMore = false,
    this.nextOffset = 0,
    this.activityStage = 0,
    this.canVote = false,
    this.sessionId = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory Ranking.fromJson(Map<String, dynamic> j) => Ranking(
        listName: _asString(j['list_name']),
        lists: _asList(j['lists'], (e) => RankList.fromJson(_asMap(e))),
        items: _asList(j['items'], (e) => RankItem.fromJson(_asMap(e))),
        hasMore: _asBool(j['has_more']),
        nextOffset: _asInt(j['next_offset']),
        activityStage: _asInt(j['activity_stage']),
        canVote: _asBool(j['can_vote']),
        sessionId: _asString(j['session_id']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'list_name': listName,
        'lists': lists.map((e) => e.toJson()).toList(),
        'items': items.map((e) => e.toJson()).toList(),
        'has_more': hasMore,
        'next_offset': nextOffset,
        'activity_stage': activityStage,
        'can_vote': canVote,
        'session_id': sessionId,
      };
}

/// Recommend 是一部短剧的相关视频单元：包含各行、单元标题，
/// 以及客户端为后续请求保留的分页会话。
class Recommend {
  final String cellTitle;
  final String sessionId;
  final List<SeriesSummary> items;

  const Recommend({
    this.cellTitle = '',
    this.sessionId = '',
    this.items = const [],
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory Recommend.fromJson(Map<String, dynamic> j) => Recommend(
        cellTitle: _asString(j['cell_title']),
        sessionId: _asString(j['session_id']),
        items: _asList(j['items'], (e) => SeriesSummary.fromJson(_asMap(e))),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'cell_title': cellTitle,
        'session_id': sessionId,
        'items': items.map((e) => e.toJson()).toList(),
      };
}

/// RelatedVideo 是小说关联的一部改编短剧（related_video 的
/// related_video_version_list 一条）：VideoVersionID 是短剧侧的
/// series_id，可直接进短剧详情；SubTitle 是副标题行（如集数/
/// 播放量文案），服务端给出时才有。
class RelatedVideo {
  final String videoVersionId;
  final String title;
  final String cover;
  final String subTitle;

  const RelatedVideo({
    this.videoVersionId = '',
    this.title = '',
    this.cover = '',
    this.subTitle = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory RelatedVideo.fromJson(Map<String, dynamic> j) => RelatedVideo(
        videoVersionId: _asString(j['video_version_id']),
        title: _asString(j['title']),
        cover: _asString(j['cover']),
        subTitle: _asString(j['sub_title']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'video_version_id': videoVersionId,
        'title': title,
        'cover': cover,
        'sub_title': subTitle,
      };
}

/// RelatedWork 是 plan 接口 show_type=547 格里的一部相关作品：
/// SeriesID 可直接进短剧详情；TagText 是服务端原样下发的角标
/// 文案（tag_info.text：家族季为「第N季」，跨改编为「同IP」）；
/// Upcoming 为真表示预约壳——集数为 0（episode_cnt=0，如废土
/// 第四季），此时副标题不写「共0集」，改写「即将上线」。
class RelatedWork {
  final String seriesId;
  final String title;
  final String cover;
  final int episodeCount;
  final String score;
  final int seasonIndex;
  final String tagText;
  final bool vertical;
  final bool upcoming;
  /// SeasonCount 是同 IP 该部剧相关行显示的季数：已上线季的
  /// 行数，取系列剧行（Seasons，与详情页选季同一份数据）逐行
  /// 判已上线后得出，待上线/预约季不计（用户 2026-12-08 定）；
  /// 季表缺号也按实际行数算（如聚宝仙盆无 S7 行、已上线
  /// 15 行，显示 15）。不是本次 plan 返回里数出来的条数——
  /// plan 每次只抽一部分季回来。全未上线时为 0，调用方据此
  /// 不显示季数。
  final int seasonCount;

  const RelatedWork({
    this.seriesId = '',
    this.title = '',
    this.cover = '',
    this.episodeCount = 0,
    this.score = '',
    this.seasonIndex = 0,
    this.tagText = '',
    this.vertical = false,
    this.upcoming = false,
    this.seasonCount = 0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory RelatedWork.fromJson(Map<String, dynamic> j) => RelatedWork(
        seriesId: _asString(j['series_id']),
        title: _asString(j['title']),
        cover: _asString(j['cover']),
        episodeCount: _asInt(j['episode_count']),
        score: _asString(j['score']),
        seasonIndex: _asInt(j['season_index']),
        tagText: _asString(j['tag_text']),
        vertical: _asBool(j['vertical']),
        upcoming: _asBool(j['upcoming']),
        seasonCount: _asInt(j['season_count']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'series_id': seriesId,
        'title': title,
        'cover': cover,
        'episode_count': episodeCount,
        'score': score,
        'season_index': seasonIndex,
        'tag_text': tagText,
        'vertical': vertical,
        'upcoming': upcoming,
        'season_count': seasonCount,
      };
}

/// ReviewAiItem 是 AI 剧评总结的一个维度（extra.ai_summary.items）。
class ReviewAiItem {
  final String dimension;
  final String text;

  const ReviewAiItem({
    this.dimension = '',
    this.text = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory ReviewAiItem.fromJson(Map<String, dynamic> j) => ReviewAiItem(
        dimension: _asString(j['dimension']),
        text: _asString(j['text']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'dimension': dimension,
        'text': text,
      };
}

/// ReviewFilterTag 是剧评页顶部的筛选标签（extra.filter_tag）：
/// 点选后以 TagID 重新请求列表（business_param.tag_id）。
class ReviewFilterTag {
  final String id;
  final String name;
  final int count;

  const ReviewFilterTag({
    this.id = '',
    this.name = '',
    this.count = 0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory ReviewFilterTag.fromJson(Map<String, dynamic> j) => ReviewFilterTag(
        id: _asString(j['id']),
        name: _asString(j['name']),
        count: _asInt(j['count']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'id': id,
        'name': name,
        'count': count,
      };
}

/// Season 是合集（多季合集）中的一项。
class Season {
  final String seriesId;
  final String title;
  /// Index 是季序号，从 1 开始。
  final int index;
  final String coverUrl;
  final int episodeCount;
  final SeriesStatus status;
  /// OnlineText 是平台给未上线季的上线文案（如 "预计12月19日上线"），
  /// 来自系列行 sub_title_list；已上线季为空。
  final String onlineText;
  /// ReserveText 是未上线季的预约文案（如 "12.2万人预约"）。
  final String reserveText;

  const Season({
    this.seriesId = '',
    this.title = '',
    this.index = 0,
    this.coverUrl = '',
    this.episodeCount = 0,
    this.status = const SeriesStatus(0),
    this.onlineText = '',
    this.reserveText = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory Season.fromJson(Map<String, dynamic> j) => Season(
        seriesId: _asString(j['series_id']),
        title: _asString(j['title']),
        index: _asInt(j['index']),
        coverUrl: _asString(j['cover_url']),
        episodeCount: _asInt(j['episode_count']),
        status: SeriesStatus(_asInt(j['status'])),
        onlineText: _asString(j['online_text']),
        reserveText: _asString(j['reserve_text']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'series_id': seriesId,
        'title': title,
        'index': index,
        'cover_url': coverUrl,
        'episode_count': episodeCount,
        'status': status.value,
        'online_text': onlineText,
        'reserve_text': reserveText,
      };
}

/// Series 是一部短剧的详情视图。
class Series {
  final String id;
  final String title;
  final String description;
  final String coverUrl;
  /// CoverExpiresAt 是 CoverURL 的签名过期时间（x-expires）；
  /// 过期后要从 API 重新获取封面。
  final String coverExpiresAt;
  final int episodeCount;
  /// Author、Category 和 Words 由分类页的行填充。
  final String author;
  final String category;
  final int words;
  /// HeatText 是服务端给的热度文案（如 "5418万热度"），来自推荐理由/次要信息行。
  final String heatText;
  /// Rating 是评分原文（如 "8.4"），只有部分列表面（搜索/榜单）提供。
  final String rating;
  /// Tags 是分类名以 "·" 连接的标签串（如 "剧情·重生·逆袭"）。
  final String tags;
  /// PlayCount 是播放量（series_play_cnt / play_cnt），可用时填充。
  /// JSON 名用 list_play_count，避免与 Series.PlayCount（play_count）冲突。
  final int listPlayCount;
  /// PlatformCode 是 video_platform（0=书籍/有声书，其余为视频平台），列表面可用时填充。
  /// JSON 名用 platform_code，避免与 Series.Platform（同名 platform）冲突。
  final int platformCode;
  /// TotalPrice 是书籍的整本币价（total_price），>0 表示该书参与金币付费；
  /// 0 表示免费。只在书籍列表面（分类落地页）填充。
  final int totalPrice;
  /// AudioBookIDs 是该小说关联的真人有声书 book_id 列表
  /// （related_audio_bookids），只在书籍列表面填充。
  final List<String> audioBookIds;
  /// Status 是发布状态；PayType 是付费墙状态。
  final SeriesStatus status;
  final PayType payType;
  /// ContentType 和 Platform 描述作品是什么、来自哪里（短剧、电影、漫剧……）。
  final ContentType contentType;
  final PlatformType platform;
  /// Heat 是原始热度分；App 将其显示为 "红果热度值N万"。
  final int heat;
  /// PlayCount 是短剧的总播放量（series_play_cnt）。
  final int playCount;
  /// FollowCount 和 DiggCount 是标题旁显示的计数。
  final int followCount;
  final int diggCount;
  /// CreatedAt 是发布时间（create_time，unix 秒）。
  final String createdAt;
  /// RightText 是集数旁的角标（"更新至12集"）。
  final String rightText;
  /// Subtitles 是标题下方的简短状态行。
  final List<String> subtitles;
  /// AgeGate 对不受限的作品为 0。
  final int ageGate;
  /// IsMultiSeason 标记属于多季合集的作品。
  final bool isMultiSeason;
  /// SeasonIndex 是该合集内的季序号，从 1 开始。
  final int seasonIndex;
  /// RelatedAlbumID 是各季共用的合集 id。
  final String relatedAlbumId;
  /// RelatedNovelBookID 是短剧改编的小说（如已公开）。
  final String relatedNovelBookId;
  /// Novel 是详情页链接的原著小说（video_relate_book），服务端给出时才有。
  final Novel? novel;
  /// Rows 是详情页的次要信息行（季、分类、演员）。
  final List<InfoRow> rows;

  const Series({
    this.id = '',
    this.title = '',
    this.description = '',
    this.coverUrl = '',
    this.coverExpiresAt = '',
    this.episodeCount = 0,
    this.author = '',
    this.category = '',
    this.words = 0,
    this.heatText = '',
    this.rating = '',
    this.tags = '',
    this.listPlayCount = 0,
    this.platformCode = 0,
    this.totalPrice = 0,
    this.audioBookIds = const [],
    this.status = const SeriesStatus(0),
    this.payType = const PayType(0),
    this.contentType = const ContentType(0),
    this.platform = const PlatformType(0),
    this.heat = 0,
    this.playCount = 0,
    this.followCount = 0,
    this.diggCount = 0,
    this.createdAt = '',
    this.rightText = '',
    this.subtitles = const [],
    this.ageGate = 0,
    this.isMultiSeason = false,
    this.seasonIndex = 0,
    this.relatedAlbumId = '',
    this.relatedNovelBookId = '',
    this.novel,
    this.rows = const [],
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory Series.fromJson(Map<String, dynamic> j) => Series(
        id: _asString(j['id']),
        title: _asString(j['title']),
        description: _asString(j['description']),
        coverUrl: _asString(j['cover_url']),
        coverExpiresAt: _asString(j['cover_expires_at']),
        episodeCount: _asInt(j['episode_count']),
        author: _asString(j['author']),
        category: _asString(j['category']),
        words: _asInt(j['words']),
        heatText: _asString(j['heat_text']),
        rating: _asString(j['rating']),
        tags: _asString(j['tags']),
        listPlayCount: _asInt(j['list_play_count']),
        platformCode: _asInt(j['platform_code']),
        totalPrice: _asInt(j['total_price']),
        audioBookIds: _asList(j['audio_book_ids'], (e) => _asString(e)),
        status: SeriesStatus(_asInt(j['status'])),
        payType: PayType(_asInt(j['pay_type'])),
        contentType: ContentType(_asInt(j['content_type'])),
        platform: PlatformType(_asInt(j['platform'])),
        heat: _asInt(j['heat']),
        playCount: _asInt(j['play_count']),
        followCount: _asInt(j['follow_count']),
        diggCount: _asInt(j['digg_count']),
        createdAt: _asString(j['created_at']),
        rightText: _asString(j['right_text']),
        subtitles: _asList(j['subtitles'], (e) => _asString(e)),
        ageGate: _asInt(j['age_gate']),
        isMultiSeason: _asBool(j['is_multi_season']),
        seasonIndex: _asInt(j['season_index']),
        relatedAlbumId: _asString(j['related_album_id']),
        relatedNovelBookId: _asString(j['related_novel_book_id']),
        novel: (j['novel'] is Map ? Novel.fromJson(_asMap(j['novel'])) : null),
        rows: _asList(j['rows'], (e) => InfoRow.fromJson(_asMap(e))),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'id': id,
        'title': title,
        'description': description,
        'cover_url': coverUrl,
        'cover_expires_at': coverExpiresAt,
        'episode_count': episodeCount,
        'author': author,
        'category': category,
        'words': words,
        'heat_text': heatText,
        'rating': rating,
        'tags': tags,
        'list_play_count': listPlayCount,
        'platform_code': platformCode,
        'total_price': totalPrice,
        'audio_book_ids': audioBookIds,
        'status': status.value,
        'pay_type': payType.value,
        'content_type': contentType.value,
        'platform': platform.value,
        'heat': heat,
        'play_count': playCount,
        'follow_count': followCount,
        'digg_count': diggCount,
        'created_at': createdAt,
        'right_text': rightText,
        'subtitles': subtitles,
        'age_gate': ageGate,
        'is_multi_season': isMultiSeason,
        'season_index': seasonIndex,
        'related_album_id': relatedAlbumId,
        'related_novel_book_id': relatedNovelBookId,
        if (novel != null) 'novel': novel!.toJson(),
        'rows': rows.map((e) => e.toJson()).toList(),
      };
}

/// SeriesDetail 是一部短剧及其分集，由批量读取返回。
class SeriesDetail {
  final Series? series;
  final List<Episode> episodes;

  const SeriesDetail({
    this.series,
    this.episodes = const [],
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory SeriesDetail.fromJson(Map<String, dynamic> j) => SeriesDetail(
        series: (j['series'] is Map ? Series.fromJson(_asMap(j['series'])) : null),
        episodes: _asList(j['episodes'], (e) => Episode.fromJson(_asMap(e))),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        if (series != null) 'series': series!.toJson(),
        'episodes': episodes.map((e) => e.toJson()).toList(),
      };
}

/// SeriesReviewItem 是一条剧评（整部剧维度的带分评论，与分集评论面板是
/// 两条流，见 Client.SeriesReviews）。在面板条目字段之外多带：评分
/// （10 分制，服务端 expand.score）、评分后文案（expand.score_suffix_text，
/// 如「观看39分钟后点评」，服务端原文）、作者身份徽章（user_tag 的
/// user_title_info，如「出品方」，含官方给的文字/底色）与 VIP 图标。
class SeriesReviewItem {
  final String id;
  final String text;
  final String userId;
  final String nickname;
  final String avatar;
  final int diggCount;
  final int replyCount;
  final int createTimestamp;
  final int offsetMs;
  final String replyToCommentId;
  final String replyToReplyId;
  final String replyToUserId;
  final String replyToNickname;
  /// Images 是附图/表情包贴纸（common.content.image_data_list），
  /// 纯贴纸评论 Text 为空、只有这一项。
  final List<CommentImage> images;
  final double score;
  final String scoreSuffix;
  final String userTitle;
  final String userTitleColor;
  final String userTitleBg;
  final String vipIcon;

  const SeriesReviewItem({
    this.id = '',
    this.text = '',
    this.userId = '',
    this.nickname = '',
    this.avatar = '',
    this.diggCount = 0,
    this.replyCount = 0,
    this.createTimestamp = 0,
    this.offsetMs = 0,
    this.replyToCommentId = '',
    this.replyToReplyId = '',
    this.replyToUserId = '',
    this.replyToNickname = '',
    this.images = const [],
    this.score = 0.0,
    this.scoreSuffix = '',
    this.userTitle = '',
    this.userTitleColor = '',
    this.userTitleBg = '',
    this.vipIcon = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory SeriesReviewItem.fromJson(Map<String, dynamic> j) => SeriesReviewItem(
        id: _asString(j['id']),
        text: _asString(j['text']),
        userId: _asString(j['user_id']),
        nickname: _asString(j['nickname']),
        avatar: _asString(j['avatar']),
        diggCount: _asInt(j['digg_count']),
        replyCount: _asInt(j['reply_count']),
        createTimestamp: _asInt(j['create_timestamp']),
        offsetMs: _asInt(j['offset_ms']),
        replyToCommentId: _asString(j['reply_to_comment_id']),
        replyToReplyId: _asString(j['reply_to_reply_id']),
        replyToUserId: _asString(j['reply_to_user_id']),
        replyToNickname: _asString(j['reply_to_nickname']),
        images: _asList(j['images'], (e) => CommentImage.fromJson(_asMap(e))),
        score: _asDouble(j['score']),
        scoreSuffix: _asString(j['score_suffix']),
        userTitle: _asString(j['user_title']),
        userTitleColor: _asString(j['user_title_color']),
        userTitleBg: _asString(j['user_title_bg']),
        vipIcon: _asString(j['vip_icon']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'id': id,
        'text': text,
        'user_id': userId,
        'nickname': nickname,
        'avatar': avatar,
        'digg_count': diggCount,
        'reply_count': replyCount,
        'create_timestamp': createTimestamp,
        'offset_ms': offsetMs,
        'reply_to_comment_id': replyToCommentId,
        'reply_to_reply_id': replyToReplyId,
        'reply_to_user_id': replyToUserId,
        'reply_to_nickname': replyToNickname,
        'images': images.map((e) => e.toJson()).toList(),
        'score': score,
        'score_suffix': scoreSuffix,
        'user_title': userTitle,
        'user_title_color': userTitleColor,
        'user_title_bg': userTitleBg,
        'vip_icon': vipIcon,
      };
}

/// SeriesReviewPage 是剧评流的一页。除评论条目与翻页游标外，首页还带
/// extra 区的整页数据：AI 总结（AiSummary 为总述，AiItems 为分维度）、
/// 筛选标签、可信分与打分人数、收藏数。翻页（带 cursor 的后续页）
/// 时这些字段服务端未必再给，调用方应保留首页的值。
class SeriesReviewPage {
  final List<SeriesReviewItem> items;
  final String cursor;
  final bool hasMore;
  final int total;
  final String aiSummary;
  final List<ReviewAiItem> aiItems;
  final List<ReviewFilterTag> filterTags;
  final double credibilityScore;
  final int credibilityCount;
  final int collectorsCount;

  const SeriesReviewPage({
    this.items = const [],
    this.cursor = '',
    this.hasMore = false,
    this.total = 0,
    this.aiSummary = '',
    this.aiItems = const [],
    this.filterTags = const [],
    this.credibilityScore = 0.0,
    this.credibilityCount = 0,
    this.collectorsCount = 0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory SeriesReviewPage.fromJson(Map<String, dynamic> j) => SeriesReviewPage(
        items: _asList(j['items'], (e) => SeriesReviewItem.fromJson(_asMap(e))),
        cursor: _asString(j['cursor']),
        hasMore: _asBool(j['has_more']),
        total: _asInt(j['total']),
        aiSummary: _asString(j['ai_summary']),
        aiItems: _asList(j['ai_items'], (e) => ReviewAiItem.fromJson(_asMap(e))),
        filterTags: _asList(j['filter_tags'], (e) => ReviewFilterTag.fromJson(_asMap(e))),
        credibilityScore: _asDouble(j['credibility_score']),
        credibilityCount: _asInt(j['credibility_count']),
        collectorsCount: _asInt(j['collectors_count']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'items': items.map((e) => e.toJson()).toList(),
        'cursor': cursor,
        'has_more': hasMore,
        'total': total,
        'ai_summary': aiSummary,
        'ai_items': aiItems.map((e) => e.toJson()).toList(),
        'filter_tags': filterTags.map((e) => e.toJson()).toList(),
        'credibility_score': credibilityScore,
        'credibility_count': credibilityCount,
        'collectors_count': collectorsCount,
      };
}

/// SeriesReviewSummary 是详情页剧评入口行要的摘要（旧版 book 剧评
/// 接口）：平台原文的人点评文案（如「114人点评」）、打分人数、评论数，
/// 以及首条剧评的评分与正文预览。整页数据走 SeriesReviews。
class SeriesReviewSummary {
  final String context;
  final int scoreCount;
  final int commentCount;
  final double firstScore;
  final String firstText;
  final bool hasFirst;

  const SeriesReviewSummary({
    this.context = '',
    this.scoreCount = 0,
    this.commentCount = 0,
    this.firstScore = 0.0,
    this.firstText = '',
    this.hasFirst = false,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory SeriesReviewSummary.fromJson(Map<String, dynamic> j) => SeriesReviewSummary(
        context: _asString(j['context']),
        scoreCount: _asInt(j['score_count']),
        commentCount: _asInt(j['comment_count']),
        firstScore: _asDouble(j['first_score']),
        firstText: _asString(j['first_text']),
        hasFirst: _asBool(j['has_first']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'context': context,
        'score_count': scoreCount,
        'comment_count': commentCount,
        'first_score': firstScore,
        'first_text': firstText,
        'has_first': hasFirst,
      };
}

/// SeriesStatus 是短剧的发布状态，由 data.video_data.series_status 携带。
///
/// 名称取自官方 App 的枚举 com.dragon.read.rpc.model.SeriesStatus（
/// SeriesUpdating、SeriesEnd、SeriesUpdateTaday、SeriesUpdateStop）；
/// 值 0 和 1 也已在线上实测。
class SeriesStatus {
  final int value;

  const SeriesStatus(this.value);

  /// SeriesUpdating 是未完结的短剧（"更新至 N 集"）。
  static const updating = SeriesStatus(0);
  /// SeriesEnd 是已完结的短剧（"全 N 集"）。
  static const end = SeriesStatus(1);
  /// SeriesUpdatedToday 是枚举中的“今日更新”状态（推断）。
  static const updatedToday = SeriesStatus(3);
  /// SeriesUpdateStopped 是枚举中的“停止更新”状态（推断）。
  static const updateStopped = SeriesStatus(4);

  @override
  bool operator ==(Object other) => other is SeriesStatus && other.value == value;

  @override
  int get hashCode => value.hashCode;

  @override
  String toString() => 'SeriesStatus($value)';
}

/// SeriesSummary 是公开目录中的一行。ID 和标题是稳定字段。
class SeriesSummary {
  final String id;
  final String title;
  final String description;
  final String coverUrl;
  /// CoverExpiresAt 是 CoverURL 的签名过期时间（x-expires）；
  /// 过期后要从 API 重新获取封面。
  final String coverExpiresAt;
  final int episodeCount;
  /// Author、Category 和 Words 由分类页的行填充。
  final String author;
  final String category;
  final int words;
  /// HeatText 是服务端给的热度文案（如 "5418万热度"），来自推荐理由/次要信息行。
  final String heatText;
  /// Rating 是评分原文（如 "8.4"），只有部分列表面（搜索/榜单）提供。
  final String rating;
  /// Tags 是分类名以 "·" 连接的标签串（如 "剧情·重生·逆袭"）。
  final String tags;
  /// PlayCount 是播放量（series_play_cnt / play_cnt），可用时填充。
  /// JSON 名用 list_play_count，避免与 Series.PlayCount（play_count）冲突。
  final int listPlayCount;
  /// PlatformCode 是 video_platform（0=书籍/有声书，其余为视频平台），列表面可用时填充。
  /// JSON 名用 platform_code，避免与 Series.Platform（同名 platform）冲突。
  final int platformCode;
  /// TotalPrice 是书籍的整本币价（total_price），>0 表示该书参与金币付费；
  /// 0 表示免费。只在书籍列表面（分类落地页）填充。
  final int totalPrice;
  /// AudioBookIDs 是该小说关联的真人有声书 book_id 列表
  /// （related_audio_bookids），只在书籍列表面填充。
  final List<String> audioBookIds;

  const SeriesSummary({
    this.id = '',
    this.title = '',
    this.description = '',
    this.coverUrl = '',
    this.coverExpiresAt = '',
    this.episodeCount = 0,
    this.author = '',
    this.category = '',
    this.words = 0,
    this.heatText = '',
    this.rating = '',
    this.tags = '',
    this.listPlayCount = 0,
    this.platformCode = 0,
    this.totalPrice = 0,
    this.audioBookIds = const [],
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory SeriesSummary.fromJson(Map<String, dynamic> j) => SeriesSummary(
        id: _asString(j['id']),
        title: _asString(j['title']),
        description: _asString(j['description']),
        coverUrl: _asString(j['cover_url']),
        coverExpiresAt: _asString(j['cover_expires_at']),
        episodeCount: _asInt(j['episode_count']),
        author: _asString(j['author']),
        category: _asString(j['category']),
        words: _asInt(j['words']),
        heatText: _asString(j['heat_text']),
        rating: _asString(j['rating']),
        tags: _asString(j['tags']),
        listPlayCount: _asInt(j['list_play_count']),
        platformCode: _asInt(j['platform_code']),
        totalPrice: _asInt(j['total_price']),
        audioBookIds: _asList(j['audio_book_ids'], (e) => _asString(e)),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'id': id,
        'title': title,
        'description': description,
        'cover_url': coverUrl,
        'cover_expires_at': coverExpiresAt,
        'episode_count': episodeCount,
        'author': author,
        'category': category,
        'words': words,
        'heat_text': heatText,
        'rating': rating,
        'tags': tags,
        'list_play_count': listPlayCount,
        'platform_code': platformCode,
        'total_price': totalPrice,
        'audio_book_ids': audioBookIds,
      };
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
class ShareInfo {
  final String text;
  final String subText;
  final String shareUrl;
  final String shortUrl;
  final String detailOptShareUrl;
  final String schema;
  final String clipboardText;
  final String copyLinkText;
  final String coverUrl;
  final String posterCoverUrl;
  final String videoCoverUrl;
  final String screenshotUrl;
  final String posterWithQrcodeText;
  final String posterNoQrcodeText;
  final String weiboShareText;
  final String uniqueShareId;
  final bool hasLandingPage;
  final int status;
  final String bookId;
  final String bookName;
  final String bookTitleFmt;
  final String bookAbstract;
  final String thumbUrl;
  final String author;
  final String category;
  final String tags;
  final int serialCount;

  const ShareInfo({
    this.text = '',
    this.subText = '',
    this.shareUrl = '',
    this.shortUrl = '',
    this.detailOptShareUrl = '',
    this.schema = '',
    this.clipboardText = '',
    this.copyLinkText = '',
    this.coverUrl = '',
    this.posterCoverUrl = '',
    this.videoCoverUrl = '',
    this.screenshotUrl = '',
    this.posterWithQrcodeText = '',
    this.posterNoQrcodeText = '',
    this.weiboShareText = '',
    this.uniqueShareId = '',
    this.hasLandingPage = false,
    this.status = 0,
    this.bookId = '',
    this.bookName = '',
    this.bookTitleFmt = '',
    this.bookAbstract = '',
    this.thumbUrl = '',
    this.author = '',
    this.category = '',
    this.tags = '',
    this.serialCount = 0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory ShareInfo.fromJson(Map<String, dynamic> j) => ShareInfo(
        text: _asString(j['text']),
        subText: _asString(j['sub_text']),
        shareUrl: _asString(j['share_url']),
        shortUrl: _asString(j['short_url']),
        detailOptShareUrl: _asString(j['detail_opt_share_url']),
        schema: _asString(j['schema']),
        clipboardText: _asString(j['clipboard_text']),
        copyLinkText: _asString(j['copy_link_text']),
        coverUrl: _asString(j['cover_url']),
        posterCoverUrl: _asString(j['poster_cover_url']),
        videoCoverUrl: _asString(j['video_cover_url']),
        screenshotUrl: _asString(j['screenshot_url']),
        posterWithQrcodeText: _asString(j['poster_with_qrcode_text']),
        posterNoQrcodeText: _asString(j['poster_no_qrcode_text']),
        weiboShareText: _asString(j['weibo_share_text']),
        uniqueShareId: _asString(j['unique_share_id']),
        hasLandingPage: _asBool(j['has_landing_page']),
        status: _asInt(j['status']),
        bookId: _asString(j['book_id']),
        bookName: _asString(j['book_name']),
        bookTitleFmt: _asString(j['book_title_fmt']),
        bookAbstract: _asString(j['book_abstract']),
        thumbUrl: _asString(j['thumb_url']),
        author: _asString(j['author']),
        category: _asString(j['category']),
        tags: _asString(j['tags']),
        serialCount: _asInt(j['serial_count']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'text': text,
        'sub_text': subText,
        'share_url': shareUrl,
        'short_url': shortUrl,
        'detail_opt_share_url': detailOptShareUrl,
        'schema': schema,
        'clipboard_text': clipboardText,
        'copy_link_text': copyLinkText,
        'cover_url': coverUrl,
        'poster_cover_url': posterCoverUrl,
        'video_cover_url': videoCoverUrl,
        'screenshot_url': screenshotUrl,
        'poster_with_qrcode_text': posterWithQrcodeText,
        'poster_no_qrcode_text': posterNoQrcodeText,
        'weibo_share_text': weiboShareText,
        'unique_share_id': uniqueShareId,
        'has_landing_page': hasLandingPage,
        'status': status,
        'book_id': bookId,
        'book_name': bookName,
        'book_title_fmt': bookTitleFmt,
        'book_abstract': bookAbstract,
        'thumb_url': thumbUrl,
        'author': author,
        'category': category,
        'tags': tags,
        'serial_count': serialCount,
      };
}

/// ShortFilterPage 是符合筛选条件的短剧的一页。
class ShortFilterPage {
  final List<SeriesSummary> items;
  final bool hasMore;
  /// Cursor 用于续取列表；它携带已展示的短剧，服务端会跳过它们。
  final String cursor;

  const ShortFilterPage({
    this.items = const [],
    this.hasMore = false,
    this.cursor = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory ShortFilterPage.fromJson(Map<String, dynamic> j) => ShortFilterPage(
        items: _asList(j['items'], (e) => SeriesSummary.fromJson(_asMap(e))),
        hasMore: _asBool(j['has_more']),
        cursor: _asString(j['cursor']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'items': items.map((e) => e.toJson()).toList(),
        'has_more': hasMore,
        'cursor': cursor,
      };
}

/// ShortRanking 是短剧榜单的一页。
class ShortRanking {
  /// Contents 是该页的目录：每个内容及其各个榜。
  final List<RankContent> contents;
  /// Content 和 Board 是本页对应的 ID。
  final String content;
  final String board;
  /// Version 是服务端上报的榜单版本。
  final String version;
  final List<RankItem> items;
  final bool hasMore;
  final String cursor;

  const ShortRanking({
    this.contents = const [],
    this.content = '',
    this.board = '',
    this.version = '',
    this.items = const [],
    this.hasMore = false,
    this.cursor = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory ShortRanking.fromJson(Map<String, dynamic> j) => ShortRanking(
        contents: _asList(j['contents'], (e) => RankContent.fromJson(_asMap(e))),
        content: _asString(j['content']),
        board: _asString(j['board']),
        version: _asString(j['version']),
        items: _asList(j['items'], (e) => RankItem.fromJson(_asMap(e))),
        hasMore: _asBool(j['has_more']),
        cursor: _asString(j['cursor']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'contents': contents.map((e) => e.toJson()).toList(),
        'content': content,
        'board': board,
        'version': version,
        'items': items.map((e) => e.toJson()).toList(),
        'has_more': hasMore,
        'cursor': cursor,
      };
}

/// Stream 是媒体模型中的一个表示形式。Protected
/// 标记官方客户端在内部解密的表示形式；sdk.ContentKey 从模型的 KeyMaterial
/// 还原它的密钥。
class VideoStream {
  /// Definition 是分辨率标签（"720p"）；Quality 是服务端的画质标签
  /// （"normal"）。
  final String definition;
  final String quality;
  final String codec;
  final int width;
  final int height;
  /// Bitrate 的单位是 bit/s；Size 是文件大小，单位是字节。
  final int bitrate;
  final int size;
  /// BackupURL 是同一文件的第二个 CDN 地址（BackupURLs 的首个，
  /// 为旧调用方保留）；BackupURLs 是全部备用 CDN 地址（不含 URL
  /// 本身、已去重），下载传输在主地址限速/失败时逐个轮换。
  final String url;
  final String backupUrl;
  final List<String> backupUrls;
  /// HLS 标记 m3u8 播放列表；Dash 标记分段（DASH）的表示形式。
  final bool hls;
  final bool dash;
  final bool protected;
  /// Encryption 是受保护流的加密方案，例如 "cenc-aes-ctr"。
  final String encryption;

  const VideoStream({
    this.definition = '',
    this.quality = '',
    this.codec = '',
    this.width = 0,
    this.height = 0,
    this.bitrate = 0,
    this.size = 0,
    this.url = '',
    this.backupUrl = '',
    this.backupUrls = const [],
    this.hls = false,
    this.dash = false,
    this.protected = false,
    this.encryption = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory VideoStream.fromJson(Map<String, dynamic> j) => VideoStream(
        definition: _asString(j['definition']),
        quality: _asString(j['quality']),
        codec: _asString(j['codec']),
        width: _asInt(j['width']),
        height: _asInt(j['height']),
        bitrate: _asInt(j['bitrate']),
        size: _asInt(j['size']),
        url: _asString(j['url']),
        backupUrl: _asString(j['backup_url']),
        backupUrls: _asList(j['backup_urls'], (e) => _asString(e)),
        hls: _asBool(j['hls']),
        dash: _asBool(j['dash']),
        protected: _asBool(j['protected']),
        encryption: _asString(j['encryption']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'definition': definition,
        'quality': quality,
        'codec': codec,
        'width': width,
        'height': height,
        'bitrate': bitrate,
        'size': size,
        'url': url,
        'backup_url': backupUrl,
        'backup_urls': backupUrls,
        'hls': hls,
        'dash': dash,
        'protected': protected,
        'encryption': encryption,
      };
}

/// Suggestion 是一条搜索建议。Text 是搜索框显示的文本；
/// Keyword 是它提交的内容（直达行为内容 ID）。
class Suggestion {
  final String text;
  final String keyword;
  /// Kind 是服务端的行类型，原样透传。
  final int kind;

  const Suggestion({
    this.text = '',
    this.keyword = '',
    this.kind = 0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory Suggestion.fromJson(Map<String, dynamic> j) => Suggestion(
        text: _asString(j['text']),
        keyword: _asString(j['keyword']),
        kind: _asInt(j['kind']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'text': text,
        'keyword': keyword,
        'kind': kind,
      };
}

/// ToneEntry 是音色表里的一条可选音色。
class ToneEntry {
  /// ID 是 TTS 音色 id（>0）；真人主播条目为 0。
  final int id;
  /// Title 是展示名：TTS 如「成熟大叔音升级版」，真人如「主播：海风飨风林」。
  final String title;
  /// Description 是 TTS 音色的风格短描述（如「超自然」），真人条目为空。
  final String description;
  /// Badge 是 TTS 音色的角标（如「多角色」），无角标时为空。
  final String badge;
  /// Human 表示真人主播条目：收听它要切到 ABookID 那本有声书以
  /// tone_id=0 播放（章节按序号与小说对齐）。TTS 条目为 false，
  /// 直接在小说 id 上以 tone_id=ID 播放。
  final bool human;
  /// ABookID 是真人主播的有声书 id；TTS 条目为空。
  final String abookId;

  const ToneEntry({
    this.id = 0,
    this.title = '',
    this.description = '',
    this.badge = '',
    this.human = false,
    this.abookId = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory ToneEntry.fromJson(Map<String, dynamic> j) => ToneEntry(
        id: _asInt(j['id']),
        title: _asString(j['title']),
        description: _asString(j['description']),
        badge: _asString(j['badge']),
        human: _asBool(j['human']),
        abookId: _asString(j['abook_id']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'id': id,
        'title': title,
        'description': description,
        'badge': badge,
        'human': human,
        'abook_id': abookId,
      };
}

/// ToneInfo 是有声书的音色信息：这本书是否有可播的音色，
/// 以及（当本书本身是有声书时）它对应的小说 book_id。
class ToneInfo {
  final String relateNovelId;
  final bool hasTones;
  /// HasAudioTones 表示本书有真人主播录制音色（audio_tones 非空）：
  /// 这类书 playinfo 用 tone_id=0 即主播原声。
  final bool hasAudioTones;
  /// RecommendTone 是服务端推荐的 TTS 音色 id（recommend_tone）；
  /// 纯 TTS 书没有 0 号音色，playinfo 必须传真实音色 id。
  final int recommendTone;
  /// TTSToneIDs 是本书可用的 TTS 音色 id 列表（tts_tones）。
  final List<int> ttsToneIds;
  /// Tones 是完整的音色表（真人主播在前、TTS 在后），带名称，供
  /// 调用方做音色选择。注意音色表要查「小说 id」的那份：小说的真人
  /// 主播是独立的有声书（ABookID），TTS 音色挂在小说 id 下；有声书
  /// 自身的音色表里 audio_tones 只含它自己。
  final List<ToneEntry> tones;

  const ToneInfo({
    this.relateNovelId = '',
    this.hasTones = false,
    this.hasAudioTones = false,
    this.recommendTone = 0,
    this.ttsToneIds = const [],
    this.tones = const [],
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory ToneInfo.fromJson(Map<String, dynamic> j) => ToneInfo(
        relateNovelId: _asString(j['relate_novel_id']),
        hasTones: _asBool(j['has_tones']),
        hasAudioTones: _asBool(j['has_audio_tones']),
        recommendTone: _asInt(j['recommend_tone']),
        ttsToneIds: _asList(j['tts_tone_ids'], (e) => _asInt(e)),
        tones: _asList(j['tones'], (e) => ToneEntry.fromJson(_asMap(e))),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'relate_novel_id': relateNovelId,
        'has_tones': hasTones,
        'has_audio_tones': hasAudioTones,
        'recommend_tone': recommendTone,
        'tts_tone_ids': ttsToneIds,
        'tones': tones.map((e) => e.toJson()).toList(),
      };
}

/// Work 是某人出演的一部短剧。
class Work {
  final String seriesId;
  final String title;
  final String description;
  final String coverUrl;
  final String coverExpiresAt;
  final int episodeCount;
  /// Tags 是卡片上的各行，例如 "爱情" 和 "70集"。
  final List<String> tags;
  /// Heat 是短剧的原始热度分；Plays 是其播放量。
  final int heat;
  final int plays;

  const Work({
    this.seriesId = '',
    this.title = '',
    this.description = '',
    this.coverUrl = '',
    this.coverExpiresAt = '',
    this.episodeCount = 0,
    this.tags = const [],
    this.heat = 0,
    this.plays = 0,
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory Work.fromJson(Map<String, dynamic> j) => Work(
        seriesId: _asString(j['series_id']),
        title: _asString(j['title']),
        description: _asString(j['description']),
        coverUrl: _asString(j['cover_url']),
        coverExpiresAt: _asString(j['cover_expires_at']),
        episodeCount: _asInt(j['episode_count']),
        tags: _asList(j['tags'], (e) => _asString(e)),
        heat: _asInt(j['heat']),
        plays: _asInt(j['plays']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'series_id': seriesId,
        'title': title,
        'description': description,
        'cover_url': coverUrl,
        'cover_expires_at': coverExpiresAt,
        'episode_count': episodeCount,
        'tags': tags,
        'heat': heat,
        'plays': plays,
      };
}

/// WorkPage 是某人作品的一页（主页上的剧作）。
class WorkPage {
  final List<Work> items;
  final bool hasMore;
  final String cursor;

  const WorkPage({
    this.items = const [],
    this.hasMore = false,
    this.cursor = '',
  });

  /// 从 Go SDK 输出的 JSON 解码；缺省的字段取零值。
  factory WorkPage.fromJson(Map<String, dynamic> j) => WorkPage(
        items: _asList(j['items'], (e) => Work.fromJson(_asMap(e))),
        hasMore: _asBool(j['has_more']),
        cursor: _asString(j['cursor']),
      );

  /// 编码成与 Go SDK 相同的 JSON。
  Map<String, dynamic> toJson() => {
        'items': items.map((e) => e.toJson()).toList(),
        'has_more': hasMore,
        'cursor': cursor,
      };
}

/// DiscoverOptions 选择一个发现页。Channel 是书城频道名，空频道即推荐。
/// Cursor 是上一页给出的令牌。
class DiscoverOptions {
  final String? cursor;
  final String? channel;

  const DiscoverOptions({this.cursor, this.channel});

  DiscoverOptions copyWith({String? cursor, String? channel}) =>
      DiscoverOptions(cursor: cursor ?? this.cursor, channel: channel ?? this.channel);

  Map<String, dynamic> toJson() => {
        if (cursor != null) 'cursor': cursor!,
        if (channel != null) 'channel': channel!,
      };
}

/// SearchOptions 选择一个搜索页。Tab 取值为综合、剧集、视频、讨论、小说、
/// 用户或听书，空 tab 即综合。Cursor 是下一个偏移量。
class SearchOptions {
  final String? cursor;
  final int? pageSize;
  final String? tab;
  /// Filters 把综合 tab 收窄到 SearchFilter* 值；选多个时互相放宽。
  /// 游标不携带这些筛选，所以要连同游标传入相同的筛选。
  final List<String>? filters;

  const SearchOptions({this.cursor, this.pageSize, this.tab, this.filters});

  SearchOptions copyWith({String? cursor, int? pageSize, String? tab, List<String>? filters}) =>
      SearchOptions(cursor: cursor ?? this.cursor, pageSize: pageSize ?? this.pageSize, tab: tab ?? this.tab, filters: filters ?? this.filters);

  Map<String, dynamic> toJson() => {
        if (cursor != null) 'cursor': cursor!,
        if (pageSize != null) 'pageSize': pageSize!,
        if (tab != null) 'tab': tab!,
        if (filters != null) 'filters': filters!,
      };
}

/// EpisodeOptions 选择一个分集页。游标不在第 1 阶段的范围内。
class EpisodeOptions {
  final String? cursor;
  final int? pageSize;

  const EpisodeOptions({this.cursor, this.pageSize});

  EpisodeOptions copyWith({String? cursor, int? pageSize}) =>
      EpisodeOptions(cursor: cursor ?? this.cursor, pageSize: pageSize ?? this.pageSize);

  Map<String, dynamic> toJson() => {
        if (cursor != null) 'cursor': cursor!,
        if (pageSize != null) 'pageSize': pageSize!,
      };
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
class DanmakuOptions {
  final String? cursor;
  final int? startMs;
  final int? pageSize;

  const DanmakuOptions({this.cursor, this.startMs, this.pageSize});

  DanmakuOptions copyWith({String? cursor, int? startMs, int? pageSize}) =>
      DanmakuOptions(cursor: cursor ?? this.cursor, startMs: startMs ?? this.startMs, pageSize: pageSize ?? this.pageSize);

  Map<String, dynamic> toJson() => {
        if (cursor != null) 'cursor': cursor!,
        if (startMs != null) 'startMs': startMs!,
        if (pageSize != null) 'pageSize': pageSize!,
      };
}

/// LandingOptions 选择一个分类落地页。
///
/// Tab 是 Categories 给出的 tab 值：8（全部，默认）、1（男生）或 0（女生）。
/// Filters 把 CategoryPage.Filters 中的筛选组键（book_status、sort_by、
/// sub_category、word_type）映射到该组的某个选项值。
/// Cursor 是上一页的 NextOffset。
class LandingOptions {
  final String? tab;
  final Map<String, String>? filters;
  final String? cursor;

  const LandingOptions({this.tab, this.filters, this.cursor});

  LandingOptions copyWith({String? tab, Map<String, String>? filters, String? cursor}) =>
      LandingOptions(tab: tab ?? this.tab, filters: filters ?? this.filters, cursor: cursor ?? this.cursor);

  Map<String, dynamic> toJson() => {
        if (tab != null) 'tab': tab!,
        if (filters != null) 'filters': filters!,
        if (cursor != null) 'cursor': cursor!,
      };
}

/// NewReleaseQuery 选择上新日历中的一天：Date 格式为 YYYYMMDD（空即今天），
/// Cursor 是上一页的 Cursor，它带有所在的日期。
class NewReleaseQuery {
  final String? date;
  final String? cursor;

  const NewReleaseQuery({this.date, this.cursor});

  NewReleaseQuery copyWith({String? date, String? cursor}) =>
      NewReleaseQuery(date: date ?? this.date, cursor: cursor ?? this.cursor);

  Map<String, dynamic> toJson() => {
        if (date != null) 'date': date!,
        if (cursor != null) 'cursor': cursor!,
      };
}

/// ShortFilterQuery 在筛选页（筛选）上挑选短剧。
///
/// Selections 把 FilterRow.Key 映射到选中的选项 Values；缺省的行即全部。
/// Cursor 是上一页的 Cursor。
class ShortFilterQuery {
  final Map<String, List<String>>? selections;
  final String? cursor;

  const ShortFilterQuery({this.selections, this.cursor});

  ShortFilterQuery copyWith({Map<String, List<String>>? selections, String? cursor}) =>
      ShortFilterQuery(selections: selections ?? this.selections, cursor: cursor ?? this.cursor);

  Map<String, dynamic> toJson() => {
        if (selections != null) 'selections': selections!,
        if (cursor != null) 'cursor': cursor!,
      };
}

/// ShortRankQuery 选择一个短剧榜单。Content 是 RankContent ID（all、human、
/// comic_series_rank、ai_playlet、series_album；空即 all），
/// Board 是它的某个 RankBoard ID（空即服务端对该 content 的默认值）。
/// Cursor 是上一页的 Cursor。
class ShortRankQuery {
  final String? content;
  final String? board;
  final String? cursor;

  const ShortRankQuery({this.content, this.board, this.cursor});

  ShortRankQuery copyWith({String? content, String? board, String? cursor}) =>
      ShortRankQuery(content: content ?? this.content, board: board ?? this.board, cursor: cursor ?? this.cursor);

  Map<String, dynamic> toJson() => {
        if (content != null) 'content': content!,
        if (board != null) 'board': board!,
        if (cursor != null) 'cursor': cursor!,
      };
}

/// CommentOptions 选择 comment/list 的一个时间窗口。StartOffsetMs 是窗口
/// 在分集时间轴上的起始毫秒（首窗为 0，之后用上一窗的 NextStartMs）；
/// Cursor 是上一窗给出的游标（首窗为空）；DurationMs 是分集总时长毫秒。
class CommentOptions {
  final int? startOffsetMs;
  final String? cursor;
  final int? durationMs;

  const CommentOptions({this.startOffsetMs, this.cursor, this.durationMs});

  CommentOptions copyWith({int? startOffsetMs, String? cursor, int? durationMs}) =>
      CommentOptions(startOffsetMs: startOffsetMs ?? this.startOffsetMs, cursor: cursor ?? this.cursor, durationMs: durationMs ?? this.durationMs);

  Map<String, dynamic> toJson() => {
        if (startOffsetMs != null) 'startOffsetMs': startOffsetMs!,
        if (cursor != null) 'cursor': cursor!,
        if (durationMs != null) 'durationMs': durationMs!,
      };
}

/// PanelCommentOptions 是评论面板流的一页请求。Cursor 是上一页给出的
/// 游标（首页为空）；Count 是每页条数（<=0 时用官方默认 10）。
class PanelCommentOptions {
  final String? cursor;
  final int? count;

  const PanelCommentOptions({this.cursor, this.count});

  PanelCommentOptions copyWith({String? cursor, int? count}) =>
      PanelCommentOptions(cursor: cursor ?? this.cursor, count: count ?? this.count);

  Map<String, dynamic> toJson() => {
        if (cursor != null) 'cursor': cursor!,
        if (count != null) 'count': count!,
      };
}

/// ReplyCommentOptions 是二级回复流的一页请求。Cursor 是上一页给出的
/// 游标（首页为空）；Count 是每页条数（<=0 时用官方默认 10）。
class ReplyCommentOptions {
  final String? cursor;
  final int? count;

  const ReplyCommentOptions({this.cursor, this.count});

  ReplyCommentOptions copyWith({String? cursor, int? count}) =>
      ReplyCommentOptions(cursor: cursor ?? this.cursor, count: count ?? this.count);

  Map<String, dynamic> toJson() => {
        if (cursor != null) 'cursor': cursor!,
        if (count != null) 'count': count!,
      };
}

/// SeriesReviewOptions 是剧评流的一页请求。Cursor 是上一页给出的游标
/// （首页为空，服务端原样回传）；Count 是每页条数（<=0 时用 10）；
/// TagID 非空时按该筛选标签过滤（extra.filter_tag 里的 tag_id）。
class SeriesReviewOptions {
  final String? cursor;
  final int? count;
  final String? tagId;

  const SeriesReviewOptions({this.cursor, this.count, this.tagId});

  SeriesReviewOptions copyWith({String? cursor, int? count, String? tagId}) =>
      SeriesReviewOptions(cursor: cursor ?? this.cursor, count: count ?? this.count, tagId: tagId ?? this.tagId);

  Map<String, dynamic> toJson() => {
        if (cursor != null) 'cursor': cursor!,
        if (count != null) 'count': count!,
        if (tagId != null) 'tag_id': tagId!,
      };
}

/// SeriesReviewReplyOptions 是剧评二级回复流的一页请求。
class SeriesReviewReplyOptions {
  final String? cursor;
  final int? count;

  const SeriesReviewReplyOptions({this.cursor, this.count});

  SeriesReviewReplyOptions copyWith({String? cursor, int? count}) =>
      SeriesReviewReplyOptions(cursor: cursor ?? this.cursor, count: count ?? this.count);

  Map<String, dynamic> toJson() => {
        if (cursor != null) 'cursor': cursor!,
        if (count != null) 'count': count!,
      };
}

/// BookDirectoryOptions 是目录增量校验参数：填上次落盘的三个 md5
/// （BookDirectory 的 BookInfoMD5/CatalogMD5/ItemListMD5），命中的段
/// 服务端不再下发（见 model.BookDirectory）。全空 = 全量拉取。
class BookDirectoryOptions {
  final String? bookInfoMd5;
  final String? catalogMd5;
  final String? itemListMd5;

  const BookDirectoryOptions({this.bookInfoMd5, this.catalogMd5, this.itemListMd5});

  BookDirectoryOptions copyWith({String? bookInfoMd5, String? catalogMd5, String? itemListMd5}) =>
      BookDirectoryOptions(bookInfoMd5: bookInfoMd5 ?? this.bookInfoMd5, catalogMd5: catalogMd5 ?? this.catalogMd5, itemListMd5: itemListMd5 ?? this.itemListMd5);

  Map<String, dynamic> toJson() => {
        if (bookInfoMd5 != null) 'book_info_md5': bookInfoMd5!,
        if (catalogMd5 != null) 'catalog_md5': catalogMd5!,
        if (itemListMd5 != null) 'item_list_md5': itemListMd5!,
      };
}

/// NovelCommentOptions 是书评/章评一页请求。Offset 是上一页给出的
/// NextOffset（首页 0）；Count <=0 时用 10。
class NovelCommentOptions {
  final int? offset;
  final int? count;

  const NovelCommentOptions({this.offset, this.count});

  NovelCommentOptions copyWith({int? offset, int? count}) =>
      NovelCommentOptions(offset: offset ?? this.offset, count: count ?? this.count);

  Map<String, dynamic> toJson() => {
        if (offset != null) 'offset': offset!,
        if (count != null) 'count': count!,
      };
}

/// NovelCommentReplyOptions 是二级/三级回复全量列表的一页请求。
/// Offset 是上一页给出的 NextOffset（首页 0）；Count <=0 时用 20
/// （服务端 50/页实测可取，热帖建议 50 减少往返）。ServiceID 取
/// 父条目的 ServiceID（书评实测 2、章评 4），服务端必传、缺失回
/// 101003；<=0 时按书评的 2 发送。
class NovelCommentReplyOptions {
  final int? offset;
  final int? count;
  final int? serviceId;

  const NovelCommentReplyOptions({this.offset, this.count, this.serviceId});

  NovelCommentReplyOptions copyWith({int? offset, int? count, int? serviceId}) =>
      NovelCommentReplyOptions(offset: offset ?? this.offset, count: count ?? this.count, serviceId: serviceId ?? this.serviceId);

  Map<String, dynamic> toJson() => {
        if (offset != null) 'offset': offset!,
        if (count != null) 'count': count!,
        if (serviceId != null) 'service_id': serviceId!,
      };
}

/// ShareInfoOptions 是 ShareInfo 的请求参数，口径对齐官方
/// Java 层构造（参考实现，未复制代码）：
///   - 小说/有声：ShareType + GroupID=book_id 即可，官方不带
///     entrance；有声另可带 ToneID。
///   - 短剧：ShareTypeVideo + GroupID=series_id，另带 AlbumID、
///     CurrentChapterID=当前集 episode_id、FirstChapterID=首集
///     episode_id、Entrance（如 video_detail_share_button /
///     video_player_share_button）、ShareTimestamp。
class ShareInfoOptions {
  final int? shareType;
  final String? groupId;
  final String? albumId;
  final String? currentChapterId;
  final String? firstChapterId;
  final String? entrance;
  final int? toneId;
  final int? shareTimestamp;
  final String? shareChannel;
  final bool? onlyShareStatus;
  final String? itemId;
  /// VideoType 对齐官方 VideoDetailVideoType：0 Default、1 PUGC。
  /// 官方短剧分享恒带（非 PUGC 为 0），故用指针区分未传与 0。
  final int? videoType;

  const ShareInfoOptions({this.shareType, this.groupId, this.albumId, this.currentChapterId, this.firstChapterId, this.entrance, this.toneId, this.shareTimestamp, this.shareChannel, this.onlyShareStatus, this.itemId, this.videoType});

  ShareInfoOptions copyWith({int? shareType, String? groupId, String? albumId, String? currentChapterId, String? firstChapterId, String? entrance, int? toneId, int? shareTimestamp, String? shareChannel, bool? onlyShareStatus, String? itemId, int? videoType}) =>
      ShareInfoOptions(shareType: shareType ?? this.shareType, groupId: groupId ?? this.groupId, albumId: albumId ?? this.albumId, currentChapterId: currentChapterId ?? this.currentChapterId, firstChapterId: firstChapterId ?? this.firstChapterId, entrance: entrance ?? this.entrance, toneId: toneId ?? this.toneId, shareTimestamp: shareTimestamp ?? this.shareTimestamp, shareChannel: shareChannel ?? this.shareChannel, onlyShareStatus: onlyShareStatus ?? this.onlyShareStatus, itemId: itemId ?? this.itemId, videoType: videoType ?? this.videoType);

  Map<String, dynamic> toJson() => {
        if (shareType != null) 'share_type': shareType!,
        if (groupId != null) 'group_id': groupId!,
        if (albumId != null) 'album_id': albumId!,
        if (currentChapterId != null) 'current_chapter_id': currentChapterId!,
        if (firstChapterId != null) 'first_chapter_id': firstChapterId!,
        if (entrance != null) 'entrance': entrance!,
        if (toneId != null) 'tone_id': toneId!,
        if (shareTimestamp != null) 'share_timestamp': shareTimestamp!,
        if (shareChannel != null) 'share_channel': shareChannel!,
        if (onlyShareStatus != null) 'only_share_status': onlyShareStatus!,
        if (itemId != null) 'item_id': itemId!,
        if (videoType != null) 'video_type': videoType!,
      };
}
