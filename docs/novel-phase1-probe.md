# Novel phase1 探针证据（2026-12-23）

性质：改代码前的 live anonymous 探针门。两轮全新匿名身份（临时档案，
AutoRotateIdentity 关），串行、间隔 ≥800ms，只记 code/字段名/计数/长度，
不落正文、评论原文、密钥、token、签名 URL。锚点书：
风月不相关 `6497813467410467854`（mid item `6497845426668962317`）、
山野珠子，竟是上古仙源 `6918665604895345677`、576 章锚点 `6946908492816976927`。
时间 2026-12-23 18:17–18:18 CST。共约 20 请求。

## 四道门结论

| 门 | 端点 | 结论 |
|---|---|---|
| 段评（段落评论计数） | GET `/reading/ugc/idea/list/v1/` | ✅ 通。`book_id+item_id+item_version` 三参齐全才 code=0；**缺 item_version 回 101003**（首章、mid 章各实证一次）。`data.idea_data` 是段号（字符串整数，0 起）→ `{idea_count, author_commented, hot_tag, comment_type_count, self_comment_count, self_commented, show_out_comments}` 的 map；首章 44 段有计数、段 0 idea_count=163。`newest_item_version` 恒空串。段评**正文** `idea/comment_list/v1/` 两种参数形状（para_index / comment_pos）均 101003，未打通——phase1 只可建计数气泡，正文待后续探针定形状。 |
| 书内搜索 | POST `/reading/bookapi/search/reader_content/v1/` | ✅ 通。body 必须**字符串** `book_id`（数字 id 回 HTTP 502）；`{book_id, query, count}` 即通。`data`: `total`（命中总数，风月 query 实测 4001–4032 浮动）、`has_more`（**整数**，剩余命中数）、`nextOffset/forwardOffset`、`search_result[]`（按章聚合：`item_id/chapter_title/order_id/version/search_high_light[]`，count 是高亮条数不是章数）、`search_high_light[]={text, content_hit_type, content_highlight_list[{highlight_position{startOffset,endOffset}, content_redirect_position{startParaId,startOffset,endParaId,endOffset}, content_redirect_position_v2{start_container_index,…}}]}`。nextOffset=10 续页实证。 |
| 热门划线 | GET `/reading/reader/book/highlight/v1/` | ⚪ 端点活（code=0）但三本锚点书 `highlight_items` 恒 `null`（62B）。匿名不可建功能，phase1 不接；后续若换热门书仍空则砍。 |
| multi-detail | GET `/reading/bookapi/multi-detail/v1/` | ✅ 通。`book_id` 逗号拼接两 id 首试 v1/ 即 code=0，`data` 是 book_info 同形对象的**数组**（len=2，字段面同 detail）。phase1 未接 SDK 方法（不在本批清单），书架/历史批量补卡时可直接按此形状接。 |

## 本批实现端点复核

| 端点 | 结果 |
|---|---|
| GET `bookapi/detail/v1/`（仅 book_id） | code=0，28KB，data ~150 字段。数值多为字符串（serial_count="209"、word_number="606599"、score="9.1"、total_price="2660"）；tags/tones/role 是逗号串；first/last_chapter_item_id+title 齐全；related_audio_book_id="0" 表示无。 |
| GET `directory/all_items/v1/`（book_id+need_version=true） | code=0，209 章 78.9KB。item 字段：item_id/title/volume_name/chapter_word_number（数字）/content_md5/version（50 字符）/first_pass_time（数字）/chapter_type（字符串）/is_review。catalog_data=null（网文），item_list=[] 恒空。 |
| 目录 md5 回传 | `field_cache_status` 是三段 `{hit, md5}`（md5 为数字串）。回传 book_info_md5/catalog_data_md5/item_data_list_md5 后：catalog/item 两段可 `hit=true` 且 body 为 null，响应 78.9KB→16.8KB；**book_info 段不命中**（md5 每次变化，计数易变），book_info 恒下发。补充实测（生产 SDK 烟测）：item 段 md5 在两个值间交替（9334566557 / 1491302595），回传旧值偶发不命中并返回全量+另一 md5，再回传即命中；**命中段不回 md5**，调用方保留旧值。SDK 据此建模 Hit 标记 + 新 md5。 |
| GET `ugc/novel_comment/book/v1/`（book_id/offset/count） | code=0，67KB，comment 9 条（count=10）、comment_cnt=1141、score_cnt=1142、has_more=true、next_offset=10、context 原文案。条目含 score/digg_count/reply_count/detail_reply_list（回复预览，reply_id/text/user_info）/user_info{user_id,user_name,user_avatar,expand_user_avatar}。 |
| GET `ugc/novel_comment/item/v1/`（book_id/item_id/offset/count） | code=0，15.5KB，章评 3 条、comment_cnt=3、has_more=false、next_offset=3。条目形状同书评（无 score）。 |

## 对实现的约束（已落实）

- idea/list 的 item_version 取目录 `Chapter.Version`，缺失即 101003——目录必须先于段评。
- reader_content 的 book_id 必须字符串；has_more 是剩余计数不是布尔。
- highlight 匿名恒空，不建入口、不做假数据。
- 目录增量：hit 段列表为空，调用方保留本地快照；book_info 不要指望命中。
- total_price/is_pub_pay/need_unlock 只作信息，绝不门控（沿 D-apis 总判）。
