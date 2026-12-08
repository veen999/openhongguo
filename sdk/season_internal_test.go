package sdk

import (
	"strconv"
	"testing"

	"github.com/beilunyang/openhongguo/sdk/model"
)

func TestSeasonBaseTitleStripsMarkers(t *testing.T) {
	cases := map[string]string{
		"全球死考：刚下刑场你让我去考试第一季": "全球死考：刚下刑场你让我去考试",
		"Silent Court 第二季":   "Silent Court",
		"Some Show 3":        "Some Show",
		"Plain Title":        "Plain Title",
	}
	for in, want := range cases {
		if got := seasonBaseTitle(in); got != want {
			t.Fatalf("seasonBaseTitle(%q) = %q want %q", in, got, want)
		}
	}
}

func TestReleasedSeasonCountRowsExcludesUpcoming(t *testing.T) {
	// 聚宝仙盆形状：季号编到第17季，S17 是预约壳，季表无 S7 行
	// （已上线行 S1–6 + S8–16 共 15 行）——按已上线行数显示 15，
	// 不按最高季号 16（用户 2026-12-08 定）。
	var seasons []model.Season
	for _, idx := range []int{1, 2, 3, 4, 5, 6, 8, 9, 10, 11, 12, 13, 14, 15, 16} {
		seasons = append(seasons, model.Season{Index: idx, EpisodeCount: 100})
	}
	seasons = append(seasons, model.Season{
		Index: 17, EpisodeCount: 0,
		OnlineText: "预计12月15日上线", ReserveText: "23.6万人预约",
	})
	if got := releasedSeasonCount(seasons); got != 15 {
		t.Fatalf("releasedSeasonCount(聚宝形状) = %d want 15", got)
	}
	// 全未上线算 0；有集数但带上线文案的行同样不算。
	upcomingOnly := []model.Season{
		{Index: 1, EpisodeCount: 0, OnlineText: "预计12月26日上线", ReserveText: "268.1万人预约"},
		{Index: 2, EpisodeCount: 60, OnlineText: "预计1月1日上线"},
	}
	if got := releasedSeasonCount(upcomingOnly); got != 0 {
		t.Fatalf("releasedSeasonCount(upcomingOnly) = %d want 0", got)
	}
	withOnlineText := []model.Season{
		{Index: 1, EpisodeCount: 100},
		{Index: 2, EpisodeCount: 60, OnlineText: "预计1月1日上线"},
	}
	if got := releasedSeasonCount(withOnlineText); got != 1 {
		t.Fatalf("releasedSeasonCount(withOnlineText) = %d want 1", got)
	}
	// 只数行，不看季号：编号跳跃或缺失都不影响计数。
	gapped := []model.Season{
		{Title: "甲第一季", EpisodeCount: 100},
		{Title: "甲第十六季", EpisodeCount: 170},
		{Title: "甲番外篇", EpisodeCount: 12},
		{Title: "甲第17季", EpisodeCount: 0, ReserveText: "1万人预约"},
	}
	if got := releasedSeasonCount(gapped); got != 3 {
		t.Fatalf("releasedSeasonCount(gapped) = %d want 3", got)
	}
}

func TestDedupeRelatedByTitleReleasedRowCount(t *testing.T) {
	// 降级路径同口径：只数已上线条目，预约壳不计，代表卡取最小季号。
	// 聚宝形状的 plan 条目（S1–6 + S8–16 已上线、S17 预约壳）应得 15。
	var out []model.RelatedWork
	for _, idx := range []int{16, 17, 1, 2, 3, 4, 5, 6, 8, 9, 10, 11, 12, 13, 14, 15} {
		out = append(out, model.RelatedWork{
			SeriesID:     strconv.Itoa(idx),
			Title:        "甲",
			EpisodeCount: 100,
			SeasonIndex:  idx,
			Upcoming:     idx == 17,
		})
	}
	deduped := dedupeRelatedByTitle(out)
	if len(deduped) != 1 || deduped[0].SeriesID != "1" || deduped[0].SeasonCount != 15 {
		t.Fatalf("dedupeRelatedByTitle = %+v want one card id=1 seasonCount=15", deduped)
	}
	// 全预约壳算 0。
	upcoming := dedupeRelatedByTitle([]model.RelatedWork{
		{SeriesID: "1", Title: "乙第一季", SeasonIndex: 1, Upcoming: true},
	})
	if len(upcoming) != 1 || upcoming[0].SeasonCount != 0 {
		t.Fatalf("dedupeRelatedByTitle(upcoming) = %+v want seasonCount=0", upcoming)
	}
}
