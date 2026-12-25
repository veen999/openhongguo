package dev.openhongguo

import android.content.Context
import dev.openhongguo.core.Core
import java.io.File
import kotlin.coroutines.resume
import kotlinx.coroutines.flow.Flow
import kotlinx.coroutines.flow.flow
import kotlinx.coroutines.suspendCancellableCoroutine
import org.json.JSONArray
import org.json.JSONObject

/** Page 是一页匿名结果。 */
data class Page<T>(
    val items: List<T> = emptyList(),
    /** 下一页的游标；没有下一页时为空。 */
    val cursor: String = "",
    val hasMore: Boolean = false,
) {
    internal companion object {
        fun <T> fromJson(o: JSONObject, item: (JSONObject) -> T) = Page(
            items = o.opt("items").asList { item(it.asObject()) },
            cursor = o.opt("cursor").asString(),
            hasMore = o.opt("has_more").asBoolean(),
        )
    }
}

/** PlaybackResult 是 resolvePlayback 的结果。 */
data class PlaybackResult(
    val playback: Playback,
    /** 加密剧集的内容密钥；未加密或推导失败时为 null。 */
    val contentKey: ContentKey? = null,
    /** 加密剧集的密钥推导失败时，说明原因。 */
    val contentKeyError: OpenhongguoException? = null,
)

/** SigningModeProbe 是 probeSigningMode 的结果：一种计算方式的单次实测。 */
data class SigningModeProbe(
    /** 被测方式："local" / "unidbg" / "frida"。 */
    val mode: String,
    /** 是否成功取到播放模型。 */
    val ok: Boolean,
    /** 本次检测耗时（毫秒）。 */
    val latencyMs: Long,
    /** 成功时模型的最高画质，如 "1080P"；失败时为空。 */
    val maxDefinition: String = "",
    /** 失败类别：empty / timeout / unreachable / error；成功时为空。 */
    val errorKind: String = "",
    /** 本次检测内是否自动轮换过身份（仅本地行）；结果为最终身份实测。 */
    val rotated: Boolean = false,
)

/** ConfigSnapshot 是上游 AB 配置的一次拉取结果（平台开关面）。 */
data class ConfigSnapshot(
    /** 拉取时刻（Unix 毫秒）。 */
    val fetchedAt: Long,
    /** 是否至少拉到了 ab_result。 */
    val ok: Boolean,
    /** video_tab 总开关。 */
    val videoTab: Boolean,
    /** 播放路径实验 dr_scene 是否命中（enable=true）。 */
    val drSceneEnabled: Boolean,
    /** 当前生效播放路径标签："V1" 或 "V2 · dr_scene"。 */
    val playbackPath: String,
    /** continue_watch 分组 ab_type；未拉到为 -1。 */
    val continueWatchType: Int,
    /** 个人化开关。 */
    val personalSwitch: Boolean,
)

/** IdentityHealth 是匿名身份健康摘要。ttreqPresent/deviceTokenPresent 只报注册捕获是否完整，不含值。 */
data class IdentityHealth(
    val registration: String = "",
    val registeredAt: Long = 0,
    val failureStreak: Int = 0,
    val lastFailureKind: String = "",
    val manualResetRecommended: Boolean = false,
    val ttreqPresent: Boolean = false,
    val deviceTokenPresent: Boolean = false,
    val storeRegion: String = "",
    /** 最近一次自动轮换时刻（Unix 毫秒，0 = 从未）。 */
    val autoRotatedAt: Long = 0,
    /** 进程内累计自动轮换次数。 */
    val autoRotations: Int = 0,
    /** 自动轮换开关当前状态。 */
    val autoRotateEnabled: Boolean = true,
) {
    internal companion object {
        fun fromJson(o: JSONObject) = IdentityHealth(
            registration = o.optString("registration", ""),
            registeredAt = o.optLong("registeredAt", 0),
            failureStreak = o.optInt("failureStreak", 0),
            lastFailureKind = o.optString("lastFailureKind", ""),
            manualResetRecommended = o.optBoolean("manualResetRecommended", false),
            ttreqPresent = o.optBoolean("ttreqPresent", false),
            deviceTokenPresent = o.optBoolean("deviceTokenPresent", false),
            storeRegion = o.optString("storeRegion", ""),
            autoRotatedAt = o.optLong("autoRotatedAt", 0),
            autoRotations = o.optInt("autoRotations", 0),
            autoRotateEnabled = o.optBoolean("autoRotateEnabled", true),
        )
    }
}

/** BatchPlaybackResult 是 resolvePlaybackBatch 的结果。 */
data class BatchPlaybackResult(
    /** 成功解析的集，按 episodeId 索引。 */
    val results: Map<String, PlaybackResult>,
    /** 解析失败的集及原因，按 episodeId 索引。 */
    val errors: Map<String, OpenhongguoException> = emptyMap(),
)

/** SdkHttpResponse 是宿主传输层返回的原始响应，body 保持原样（可能 gzip）。 */
data class SdkHttpResponse(
    val status: Int,
    /** 响应头名→值，不含 Set-Cookie/Cookie。 */
    val headers: Map<String, String> = emptyMap(),
    /** Set-Cookie 的名值对。 */
    val cookies: Map<String, String> = emptyMap(),
    val body: ByteArray = ByteArray(0),
)

/**
 * SdkHttpTransport 由宿主注入（Android 侧 OkHttp 实现），SDK 的每个请求
 * 都经它发送。在 SDK 线程里同步调用，必须线程安全；只有收不到响应时
 * 才抛异常，HTTP 错误状态码作为 SdkHttpResponse 返回。
 */
fun interface SdkHttpTransport {
    fun execute(method: String, url: String, headers: Map<String, String>, body: ByteArray): SdkHttpResponse
}

/** ClientOptions 是 OpenhongguoClient 的设置，全部可选。 */
data class ClientOptions(
    /** 读取类接口的地址，如 "https://host"；默认与 App 一致。 */
    val apiOrigin: String? = null,
    /** 设备注册接口的地址；默认与 App 一致。 */
    val registerOrigin: String? = null,
    /** 短剧筛选和活动榜接口的地址；默认与 App 一致。 */
    val distributionOrigin: String? = null,
    /** 可重试的失败最多尝试几次，默认 3；0 或 1 表示不重试。 */
    val retryAttempts: Int = 3,
    /** 已废弃并忽略：SDK 永不自动换匿名身份，重置只能由用户手动触发。 */
    val deviceResets: Int = 0,
    /** 新统一身份自称的机型；为空时用与播放签名模板一致的默认画像。 */
    val device: Device? = null,
    /** 接收诊断日志，在 SDK 的线程里调用；日志里的 URL 已经脱敏。 */
    val logger: ((String) -> Unit)? = null,
    /**
     * openhongguo-signer 签名服务的地址，如 "https://signer.example.com"。
     * 为空时用内置的签名实现；设置后，请求签名交给签名服务。
     */
    val signerUrl: String? = null,
    /** 签名服务的 token，服务端设置了 SIGNER_TOKEN 时才需要。 */
    val signerToken: String? = null,
    /**
     * 宿主传输层（OkHttp）；为空时用 SDK 内置 Go net/http 发送。
     * 传输层指纹对照实验用：同一身份切换传输层看上游发放是否变化。
     */
    val httpTransport: SdkHttpTransport? = null,
) {
    internal fun toJson(): JSONObject = JSONObject().apply {
        put("apiOrigin", apiOrigin)
        put("registerOrigin", registerOrigin)
        put("distributionOrigin", distributionOrigin)
        put("retryAttempts", retryAttempts)
        put("deviceResets", deviceResets)
        put("device", device?.toJson())
        put("signerUrl", signerUrl)
        put("signerToken", signerToken)
    }
}

/**
 * Engine 发起一次按名字的调用，结果的 JSON 交给 done；返回的函数用来取消。
 * 正式实现是 Go 编译出的 core 库，测试里换成假的。
 */
internal fun interface Engine {
    fun start(method: String, args: String, done: (String) -> Unit): () -> Unit
}

private class GoEngine(private val client: dev.openhongguo.core.Client) : Engine {
    override fun start(method: String, args: String, done: (String) -> Unit): () -> Unit {
        val call = client.start(method, args) { done(it) }
        return { call.cancel() }
    }
}

/**
 * OpenhongguoClient 是红果短剧的匿名客户端。所有方法都是挂起函数，
 * 可以在任何线程调用，失败时抛出 OpenhongguoException；协程取消时，
 * 进行中的请求随之取消。同一个客户端可以并发使用。
 */
class OpenhongguoClient internal constructor(private val engine: Engine) {
    companion object {
        /**
         * 创建客户端，设备档案保存在 App 的 noBackupFilesDir 下，
         * 不会随系统备份迁移到别的手机。首次请求时注册一台匿名设备。
         */
        @JvmStatic
        @JvmOverloads
        fun create(context: Context, options: ClientOptions = ClientOptions()): OpenhongguoClient =
            create(File(context.noBackupFilesDir, "openhongguo/anonymous.json"), options)

        /** 创建客户端，设备档案保存在 profile 文件里，目录不存在时自动创建。 */
        @JvmStatic
        @JvmOverloads
        fun create(profile: File, options: ClientOptions = ClientOptions()): OpenhongguoClient {
            val logger = options.logger?.let { log -> dev.openhongguo.core.Logger { log(it) } }
            val client = try {
                val transport = options.httpTransport
                if (transport == null) {
                    Core.newClient(profile.path, options.toJson().toString(), logger)
                } else {
                    Core.newClientWithTransport(
                        profile.path, options.toJson().toString(), logger,
                        dev.openhongguo.core.HttpTransport { method, url, headersJSON, body ->
                            val headers = JSONObject(headersJSON ?: "{}").let { o ->
                                o.keys().asSequence().associateWith { o.optString(it) }
                            }
                            val resp = transport.execute(method, url, headers, body ?: ByteArray(0))
                            dev.openhongguo.core.HttpResponse().apply {
                                setStatus(resp.status.toLong())
                                setHeaders(JSONObject(resp.headers).toString())
                                setCookies(JSONObject(resp.cookies).toString())
                                setBody(resp.body)
                            }
                        },
                    )
                }
            } catch (e: Exception) {
                throw OpenhongguoException.parse(e.message)
            }
            return OpenhongguoClient(GoEngine(client))
        }
    }

    /** 加载一个书城频道（默认“推荐”）。 */
    suspend fun discover(options: DiscoverOptions = DiscoverOptions()): Page<SeriesSummary> =
        page(call("discover", options.toJson()), SeriesSummary::fromJson)

    /** 搜索短剧。 */
    suspend fun search(query: String, options: SearchOptions = SearchOptions()): Page<SeriesSummary> =
        page(call("search", query, options.toJson()), SeriesSummary::fromJson)

    /** 搜索联想词。 */
    suspend fun suggest(prefix: String): List<Suggestion> =
        call("suggest", prefix).asList { Suggestion.fromJson(it.asObject()) }

    /** 搜索页的“猜你想搜”和热搜榜。 */
    suspend fun hotSearch(): HotSearch = HotSearch.fromJson(call("hotSearch").asObject())

    /** 搜索框里滚动的提示词。 */
    suspend fun searchCues(): List<String> = call("searchCues").asList { it.asString() }

    /** 上新日历的一天。 */
    suspend fun newReleases(query: NewReleaseQuery = NewReleaseQuery()): NewReleasePage =
        NewReleasePage.fromJson(call("newReleases", query.toJson()).asObject())

    /** 预告榜的一页（远期已宣布作品，cursor 空为第一页）。 */
    suspend fun upcoming(cursor: String = ""): NewReleasePage =
        NewReleasePage.fromJson(call("upcoming", cursor).asObject())

    /** 一部剧的详情。 */
    suspend fun getSeries(seriesId: String): Series = Series.fromJson(call("getSeries", seriesId).asObject())

    /** 一次读取多部剧及其各集，按请求顺序返回。 */
    suspend fun getSeriesBatch(seriesIds: List<String>): List<SeriesDetail> =
        call("getSeriesBatch", JSONArray(seriesIds)).asList { SeriesDetail.fromJson(it.asObject()) }

    /** 单部短剧全量详情（multi_video_detail 无场景段版式）：结构与 getSeriesBatch 单条一致，含原著小说全量字段；失败时调用方回退 getSeriesBatch。 */
    suspend fun getSeriesDetailV1(seriesId: String): SeriesDetail =
        SeriesDetail.fromJson(call("getSeriesDetailV1", seriesId).asObject())

    /** 小说关联的改编短剧列表（小说→短剧）；无改编时返回空列表。 */
    suspend fun relatedVideo(bookId: String): List<RelatedVideo> =
        call("relatedVideo", bookId).asList { RelatedVideo.fromJson(it.asObject()) }

    /** 一部短剧的相关作品（详情页「相关短剧」区）：plan 接口一次取回，家族季已按角标排除、只留跨改编；无跨改编时返回空列表。 */
    suspend fun relatedWorks(seriesId: String): List<RelatedWork> =
        call("relatedWorks", seriesId).asList { RelatedWork.fromJson(it.asObject()) }

    /** 详情页「猜你喜欢」（plan 506 格）：507 短剧直出；全是 557 图文贴时展开 cell/change 拿 504 帖子；都没有时返回空结果。 */
    suspend fun guessYouLike(seriesId: String): GuessYouLike =
        GuessYouLike.fromJson(call("guessYouLike", seriesId).asObject())

    /** 清掉猜你喜欢的分页会话：详情页每次进页先调一次，同部剧重进时首轮重新出新（否则旧会话的已见 id 已满、续拉只回 0 新内容）。 */
    suspend fun resetGuessYouLike() {
        call("resetGuessYouLike")
    }

    /** 一部剧的分集列表。 */
    suspend fun listEpisodes(seriesId: String, options: EpisodeOptions = EpisodeOptions()): Page<Episode> =
        page(call("listEpisodes", seriesId, options.toJson()), Episode::fromJson)

    /** 一集的弹幕，一页；翻到 hasMore 为假为止。 */
    suspend fun listDanmaku(seriesId: String, episodeId: String, options: DanmakuOptions = DanmakuOptions()): DanmakuPage =
        DanmakuPage.fromJson(call("listDanmaku", seriesId, episodeId, options.toJson()).asObject())

    /** 多季剧的全部季。 */
    suspend fun seasons(seriesId: String): Album = Album.fromJson(call("seasons", seriesId).asObject())

    /** 一部剧的相关推荐。 */
    suspend fun seriesRecommend(seriesId: String): Recommend =
        Recommend.fromJson(call("seriesRecommend", seriesId).asObject())

    /** 一个合集及其各季。 */
    suspend fun getAlbum(albumId: String): Album = Album.fromJson(call("getAlbum", albumId).asObject())

    /** 短剧排行榜的一页。 */
    suspend fun shortRank(query: ShortRankQuery = ShortRankQuery()): ShortRanking =
        ShortRanking.fromJson(call("shortRank", query.toJson()).asObject())

    /** 短剧筛选面板；genre 如 "comic_series"。 */
    suspend fun shortFilterPanel(genre: String = ""): List<FilterRow> =
        call("shortFilterPanel", genre).asList { FilterRow.fromJson(it.asObject()) }

    /** 按筛选条件列出短剧。 */
    suspend fun shortFilter(query: ShortFilterQuery = ShortFilterQuery()): ShortFilterPage =
        ShortFilterPage.fromJson(call("shortFilter", query.toJson()).asObject())

    /** 活动榜单。 */
    suspend fun ranking(activityId: String, rankListId: String): Ranking =
        Ranking.fromJson(call("ranking", activityId, rankListId).asObject())

    /** 书城榜单的一页。 */
    suspend fun rankRows(cellId: String, offset: Int = 0): Ranking =
        Ranking.fromJson(call("rankRows", cellId, offset).asObject())

    /** 书城榜单的类型。 */
    suspend fun rankGroups(): List<RankList> = call("rankGroups").asList { RankList.fromJson(it.asObject()) }

    /** 演员或角色主页。 */
    suspend fun person(userId: String): Person = Person.fromJson(call("person", userId).asObject())

    /** 演员的作品，一页。 */
    suspend fun personWorks(userId: String, cursor: String = ""): WorkPage =
        WorkPage.fromJson(call("personWorks", userId, cursor).asObject())

    /** 一集的评论与弹幕，一个时间窗口；翻页把上一窗的 nextStartMs 和 cursor 填回 options。 */
    suspend fun commentList(episodeId: String, seriesId: String, options: CommentOptions = CommentOptions()): CommentPage =
        CommentPage.fromJson(call("commentList", episodeId, seriesId, options.toJson()).asObject())

    /** 一集的官方评论面板流（带昵称/头像/时间/回复数）；翻页把上一页的 cursor 填回 options。 */
    suspend fun commentPanelList(episodeId: String, seriesId: String, options: PanelCommentOptions = PanelCommentOptions()): CommentPanelPage =
        CommentPanelPage.fromJson(call("commentPanelList", episodeId, seriesId, options.toJson()).asObject())

    /**
     * 一条评论的二级回复；commentId 传二级回复 id 即得其三级
     * （平铺，replyToReplyId/replyToNickname 指认被回者，二级条目
     * replyCount 是三级数）。顺序原样保留上游（最新/热度优先），
     * 不按时间重排；跨页按返回先后拼接、只按 id 去重保留首次位置。
     */
    suspend fun commentReplyList(commentId: String, episodeId: String, seriesId: String, options: ReplyCommentOptions = ReplyCommentOptions()): CommentPanelPage =
        CommentPanelPage.fromJson(call("commentReplyList", commentId, episodeId, seriesId, options.toJson()).asObject())

    /** 一页剧评（整部剧的带分评论；首页带 AI 总结/筛选标签/可信分）；翻页把上一页的 cursor 填回 options，点标签把 tagId 填回 options。 */
    suspend fun seriesReviews(seriesId: String, options: SeriesReviewOptions = SeriesReviewOptions()): SeriesReviewPage =
        SeriesReviewPage.fromJson(call("seriesReviews", seriesId, options.toJson()).asObject())

    /**
     * 一条剧评的二级回复；commentId 传二级回复 id 即得其三级全量（平铺，
     * replyToReplyId/replyToNickname 指认被回者）。顺序原样保留上游
     * （最新/热度优先），不按时间重排；total 是二级+三级合计；
     * 跨页按返回先后拼接、只按 id 去重保留首次位置，count 建议 50。
     * 翻页把上一页的 cursor 填回 options。
     */
    suspend fun seriesReviewReplies(commentId: String, seriesId: String, options: SeriesReviewReplyOptions = SeriesReviewReplyOptions()): CommentPanelPage =
        CommentPanelPage.fromJson(call("seriesReviewReplies", commentId, seriesId, options.toJson()).asObject())

    /** 详情页剧评入口行的摘要（人点评文案 + 首条剧评）。 */
    suspend fun seriesReviewSummary(seriesId: String): SeriesReviewSummary =
        SeriesReviewSummary.fromJson(call("seriesReviewSummary", seriesId).asObject())

    /** 书籍分类的标签页。 */
    suspend fun categories(categoryId: String): CategoryPage =
        CategoryPage.fromJson(call("categories", categoryId).asObject())

    /** 书籍分类下的列表。 */
    suspend fun categoryLanding(categoryId: String, options: LandingOptions = LandingOptions()): CategoryPage =
        CategoryPage.fromJson(call("categoryLanding", categoryId, options.toJson()).asObject())

    /**
     * 一集的播放模型；加密剧集同时给出内容密钥。
     * forDownload=true 为下载取址：一致形状通道优先，链接等级与
     * 统一身份一致、不易撞 CDN 突发限速；播放取址保持默认链序。
     * speculative=true 为投机取址（预加载/预热）：单遍取址链、
     * 失败即返，永不轮换身份、不重试、不远程兜底；真正播放时
     * 用默认 false 走完整编排。批量预取/投机拿到的模型进 SDK
     * 模型缓存，后续 resolvePlayback 未过期直接复用；
     * refreshModel=true 绕过缓存强制重取（地址失效重取址用）。
     */
    suspend fun resolvePlayback(
        episodeId: String,
        forDownload: Boolean = false,
        speculative: Boolean = false,
        refreshModel: Boolean = false,
    ): PlaybackResult {
        val o = if (forDownload || speculative || refreshModel) {
            val opts = JSONObject()
            if (forDownload) opts.put("for_download", true)
            if (speculative) opts.put("speculative", true)
            if (refreshModel) opts.put("refresh_model", true)
            call("resolvePlayback", episodeId, opts).asObject()
        } else {
            call("resolvePlayback", episodeId).asObject()
        }
        return PlaybackResult(
            playback = Playback.fromJson(o.opt("playback").asObject()),
            contentKey = (o.opt("contentKey") as? JSONObject)?.let(ContentKey::fromJson),
            contentKeyError = (o.opt("contentKeyError") as? JSONObject)?.let(OpenhongguoException::fromJson),
        )
    }

    /**
     * 多集的播放模型：官方 multi 批量一次请求拿回多集（同一播放
     * 身份复用，普通短剧 key "1"），模型进 SDK 缓存供后续单集
     * 复用。speculative=true 为预取（current+next 窗口）：只发
     * 批量请求、不逐集整链回退、不轮换身份。results 只含成功
     * 的集，errors 逐集给出失败原因。
     */
    suspend fun resolvePlaybackBatch(
        episodeIds: List<String>,
        forDownload: Boolean = false,
        speculative: Boolean = false,
    ): BatchPlaybackResult {
        val o = if (forDownload || speculative) {
            val opts = JSONObject()
            if (forDownload) opts.put("for_download", true)
            if (speculative) opts.put("speculative", true)
            call("resolvePlaybackBatch", JSONArray(episodeIds), opts).asObject()
        } else {
            call("resolvePlaybackBatch", JSONArray(episodeIds)).asObject()
        }
        val results = mutableMapOf<String, PlaybackResult>()
        (o.opt("results") as? JSONObject)?.let { r ->
            for (k in r.keys()) {
                val e = r.getJSONObject(k)
                results[k] = PlaybackResult(
                    playback = Playback.fromJson(e.opt("playback").asObject()),
                    contentKey = (e.opt("contentKey") as? JSONObject)?.let(ContentKey::fromJson),
                    contentKeyError = (e.opt("contentKeyError") as? JSONObject)?.let(OpenhongguoException::fromJson),
                )
            }
        }
        val errors = mutableMapOf<String, OpenhongguoException>()
        (o.opt("errors") as? JSONObject)?.let { r ->
            for (k in r.keys()) errors[k] = OpenhongguoException.fromJson(r.getJSONObject(k))
        }
        return BatchPlaybackResult(results, errors)
    }

    /** 检测一种计算方式当前是否可用：真实取址一次（不改变当前计算方式与自动切换状态），返回可用性、耗时（毫秒）、最高画质与失败类别。 */
    suspend fun probeSigningMode(mode: String): SigningModeProbe {
        val o = call("probeSigningMode", mode).asObject()
        return SigningModeProbe(
            mode = o.optString("mode", mode),
            ok = o.optBoolean("ok"),
            latencyMs = o.optLong("latencyMs"),
            maxDefinition = o.optString("maxDefinition", ""),
            errorKind = o.optString("errorKind", ""),
            rotated = o.optBoolean("rotated", false),
        )
    }

    /** 拉取上游 AB 配置快照：平台开关（video_tab / dr_scene 等）随即在 SDK 内生效（dr_scene 决定播放路径），快照供界面展示。 */
    suspend fun configSnapshot(): ConfigSnapshot {
        val o = call("configSnapshot").asObject()
        return ConfigSnapshot(
            fetchedAt = o.optLong("fetchedAt"),
            ok = o.optBoolean("ok"),
            videoTab = o.optBoolean("videoTab"),
            drSceneEnabled = o.optBoolean("drSceneEnabled"),
            playbackPath = o.optString("playbackPath", "V1"),
            continueWatchType = o.optInt("continueWatchType", -1),
            personalSwitch = o.optBoolean("personalSwitch"),
        )
    }

    /** 顺序探测至多两条关键本地通道；新鲜的持久化判定直接复用、零请求。冷启动不应调用。 */
    suspend fun probePlaybackChannels(): Map<String, Boolean> {
        val o = call("probePlaybackChannels").asObject()
        val out = LinkedHashMap<String, Boolean>()
        for (k in o.keys()) out[k] = o.optBoolean(k)
        return out
    }

    /** 一章有声书的播放模型；加密章节同时给出内容密钥。按章单独取模，不要批量。 */
    suspend fun audioPlayback(bookId: String, itemId: String, toneId: Int = 0): PlaybackResult {
        val o = call("audioPlayback", bookId, itemId, toneId).asObject()
        return PlaybackResult(
            playback = Playback.fromJson(o.opt("playback").asObject()),
            contentKey = (o.opt("contentKey") as? JSONObject)?.let(ContentKey::fromJson),
            contentKeyError = (o.opt("contentKeyError") as? JSONObject)?.let(OpenhongguoException::fromJson),
        )
    }

    /** 一本书的音色信息：是否有可播音色，本书若是有声书则给出对应的小说 id。 */
    suspend fun toneInfo(bookId: String): ToneInfo =
        ToneInfo.fromJson(call("toneInfo", bookId).asObject())

    /** 一章小说正文（已解密）；内容键绑定失效时 SDK 先自愈重注册重试一次，仍失败才抛 CONTENT_LOCKED（不是付费墙）。 */
    suspend fun chapterContent(bookId: String, itemId: String): ChapterContent =
        ChapterContent.fromJson(call("chapterContent", bookId, itemId).asObject())

    /** 一本小说的详情本体（作者/字数/评分/首末章/关联有声书）。 */
    suspend fun bookDetail(bookId: String): BookDetail =
        BookDetail.fromJson(call("bookDetail", bookId).asObject())

    /** 一本小说的改编短剧/漫剧列表（阅读器「更多改编」）；无改编时返回空列表。 */
    suspend fun bookAdaptations(bookId: String): List<BookAdaptation> =
        call("bookAdaptations", bookId).asList { BookAdaptation.fromJson(it.asObject()) }

    /**
     * 官方分享载荷（share/info）：options.shareType 0 小说/1 有声/7 短剧，
     * groupId 为 book_id/series_id。短剧匿名可得 shareUrl/shortUrl/
     * clipboardText/thumbUrl；小说/有声匿名实测 share_url 为空（服务端
     * 只回 unique_share_id），此时抛错，调用方降级本地文案+公开书页链接。
     */
    suspend fun shareInfo(options: ShareInfoOptions): ShareInfo =
        ShareInfo.fromJson(call("shareInfo", options.toJson()).asObject())

    /** 整本章节目录；options 带上次落盘 md5 时命中的段不再下发（hit 标记为真、列表为空，保留本地快照）。 */
    suspend fun bookDirectory(bookId: String, options: BookDirectoryOptions = BookDirectoryOptions()): BookDirectory =
        BookDirectory.fromJson(call("bookDirectory", bookId, options.toJson()).asObject())

    /**
     * 目录「详细（显示摘要）」的章节摘要（item_summary/mget，SDK 内
     * 100 章/批串行）：返回顺序与请求无关、按 itemId 对齐；isReview
     * 的摘要官方不展示。大书请求数多，只在切到详细模式时拉并缓存。
     */
    suspend fun chapterSummaries(bookId: String, itemIds: List<String>): List<ChapterSummary> =
        call("chapterSummaries", bookId, JSONArray(itemIds)).asList { ChapterSummary.fromJson(it.asObject()) }

    /** 一页小说书评（详情页书评区）；翻页把返回的 nextOffset 填回 options.offset。 */
    suspend fun novelBookComments(bookId: String, options: NovelCommentOptions = NovelCommentOptions()): NovelCommentPage =
        NovelCommentPage.fromJson(call("novelBookComments", bookId, options.toJson()).asObject())

    /** 一页章节评论（章末评论区）；分页口径同 novelBookComments。 */
    suspend fun novelChapterComments(bookId: String, itemId: String, options: NovelCommentOptions = NovelCommentOptions()): NovelCommentPage =
        NovelCommentPage.fromJson(call("novelChapterComments", bookId, itemId, options.toJson()).asObject())

    /**
     * 一条书评的二级回复全量一页；options.serviceId 传书评条目的 serviceId，
     * 翻页把 nextOffset 填回 options.offset。顺序原样保留上游
     * （服务端热度序分页），不重排；跨页只按 id 去重保留首次位置。
     */
    suspend fun novelBookCommentReplies(bookId: String, commentId: String, options: NovelCommentReplyOptions = NovelCommentReplyOptions()): NovelReplyPage =
        NovelReplyPage.fromJson(call("novelBookCommentReplies", bookId, commentId, options.toJson()).asObject())

    /**
     * 一条二级回复下挂的三级回复全量一页（平铺，replyToReplyId 指认被回的那条，
     * "0" 为直接回锚点）；服务端时间正序分页，顺序原样保留上游。
     */
    suspend fun novelBookReplyReplies(bookId: String, commentId: String, replyId: String, options: NovelCommentReplyOptions = NovelCommentReplyOptions()): NovelReplyPage =
        NovelReplyPage.fromJson(call("novelBookReplyReplies", bookId, commentId, replyId, options.toJson()).asObject())

    /** 用户手动重置匿名身份：丢弃当前身份并立即注册一台新的统一身份。 */
    suspend fun resetDevice() {
        call("resetDevice")
    }

    /** 开关自动身份轮换：本地取址连续两轮整链空发放后自动换新身份重试（默认开）。 */
    suspend fun setAutoRotateIdentity(enabled: Boolean) {
        call("setAutoRotateIdentity", enabled)
    }

    /** 当前匿名身份健康摘要（不含身份标识），供界面提示手动重置。 */
    suspend fun identityHealth(): IdentityHealth =
        IdentityHealth.fromJson(call("identityHealth").asObject())

    /** 设置播放取址的计算方式："local" 本地计算（默认）/ "unidbg" / "frida" 远程计算。只影响播放取址。 */
    suspend fun setSigningMode(mode: String) {
        call("setSigningMode", mode)
    }

    /** 用户在算法模式弹层亲手确认计算方式：立即按所选生效（同值重选也算数），并作废在途后台复核的旧结论。 */
    suspend fun userConfirmSigningMode(mode: String) {
        call("userConfirmSigningMode", mode)
    }

    /** 设置同步专用：把策略层自动切换出的实际生效方式镜像回 SDK（如重启后恢复）。不改动用户选择锚点，本地恢复探测继续工作。 */
    suspend fun setSigningModeAuto(mode: String) {
        call("setSigningModeAuto", mode)
    }

    /** 当前实际生效的计算方式："local" / "unidbg" / "frida"。本地取址失败会自动切到 unidbg，本地恢复后自动切回。 */
    suspend fun effectiveSigningMode(): String = call("effectiveSigningMode").asString()

    /** 沿着游标逐部返回书城频道的剧，去掉跨页重复。 */
    fun discoverAll(options: DiscoverOptions = DiscoverOptions(), maxPages: Int = Int.MAX_VALUE): Flow<SeriesSummary> =
        walk(options.cursor, maxPages) { discover(options.copy(cursor = it)) }

    /** 沿着游标逐部返回搜索结果，去掉跨页重复。 */
    fun searchAll(query: String, options: SearchOptions = SearchOptions(), maxPages: Int = Int.MAX_VALUE): Flow<SeriesSummary> =
        walk(options.cursor, maxPages) { search(query, options.copy(cursor = it)) }

    private fun walk(start: String?, maxPages: Int, fetch: suspend (String) -> Page<SeriesSummary>): Flow<SeriesSummary> = flow {
        val seen = HashSet<String>()
        var cursor = start.orEmpty()
        for (pages in 0 until maxPages) {
            val page = fetch(cursor)
            for (item in page.items) {
                if (seen.add(item.id)) emit(item)
            }
            if (!page.hasMore || page.cursor.isEmpty()) return@flow
            cursor = page.cursor
        }
    }

    private fun <T> page(v: Any?, item: (JSONObject) -> T): Page<T> = Page.fromJson(v.asObject(), item)

    /** call 调用 Go 端的方法，返回结果的 JSON 值（JSONObject、JSONArray 或基本类型）。 */
    private suspend fun call(method: String, vararg args: Any?): Any? {
        val a = JSONArray()
        for (arg in args) a.put(arg ?: JSONObject.NULL)
        val out = suspendCancellableCoroutine { cont ->
            val cancel = engine.start(method, a.toString()) { cont.resume(it) }
            cont.invokeOnCancellation { cancel() }
        }
        val env = JSONObject(out)
        env.optJSONObject("error")?.let { throw OpenhongguoException.fromJson(it) }
        return env.opt("result")
    }
}
