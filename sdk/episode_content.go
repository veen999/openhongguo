package sdk

import "github.com/beilunyang/openhongguo/sdk/model"

// epContentCacheCap 是分集 content_type 登记表上限：长驻进程
// 刷过成千上万集时旧实现无界增长。超限时淘汰约四分之一旧登记
// （map 迭代序即任意序；被淘汰集取址回落默认分桶 + PUGC 兜底
// 重试，不影响正确性），不整表清空以免刚登记的整部剧被冲掉。
const epContentCacheCap = 4096

// evictEpContentLocked 在登记新集前腾位。调用方持有 epContentMu。
func (c *Client) evictEpContentLocked(incoming int) {
	if len(c.epContentTypes)+incoming <= epContentCacheCap {
		return
	}
	target := epContentCacheCap - incoming
	if target < 0 {
		target = 0
	}
	// 至少腾出四分之一，避免每登记一集就扫一遍表。
	if quarter := epContentCacheCap * 3 / 4; target > quarter {
		target = quarter
	}
	for id := range c.epContentTypes {
		if len(c.epContentTypes) <= target {
			break
		}
		delete(c.epContentTypes, id)
	}
}

// noteEpisodeContentTypes 登记一批分集的 content_type（详情/选集解析
// 后调用）。取址时据此组 video_model 请求体：上游对 PUGC(1001) 等
// 类型要求请求 content_type 与单集真实类型一致，写死 1 会被回
// 101000（2026-11-26 实测）。ContentUnknown(0) 不登记，保留默认。
func (c *Client) noteEpisodeContentTypes(episodes []model.Episode) {
	if len(episodes) == 0 {
		return
	}
	c.epContentMu.Lock()
	defer c.epContentMu.Unlock()
	if c.epContentTypes == nil {
		c.epContentTypes = map[string]model.ContentType{}
	}
	if len(episodes) > epContentCacheCap {
		// 单批本身超上限：只登记最新 cap 集，表大小恒有界。
		episodes = episodes[len(episodes)-epContentCacheCap:]
	}
	c.evictEpContentLocked(len(episodes))
	for _, ep := range episodes {
		if ep.ID != "" && ep.ContentType != model.ContentUnknown {
			c.epContentTypes[ep.ID] = ep.ContentType
		}
	}
}

// noteEpisodeContentType 登记单集的 content_type（一集兜底重试命中后
// 回写，后续同集直接用对的值）。
func (c *Client) noteEpisodeContentType(episodeID string, ct model.ContentType) {
	if episodeID == "" || ct == model.ContentUnknown {
		return
	}
	c.epContentMu.Lock()
	defer c.epContentMu.Unlock()
	if c.epContentTypes == nil {
		c.epContentTypes = map[string]model.ContentType{}
	}
	if _, ok := c.epContentTypes[episodeID]; !ok {
		c.evictEpContentLocked(1)
	}
	c.epContentTypes[episodeID] = ct
}

// episodeContentType 返回登记过的分集 content_type；未登记返回
// ContentUnknown(0)，调用方回落默认 1。
func (c *Client) episodeContentType(episodeID string) model.ContentType {
	c.epContentMu.Lock()
	defer c.epContentMu.Unlock()
	return c.epContentTypes[episodeID]
}
