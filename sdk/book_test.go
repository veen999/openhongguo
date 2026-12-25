package sdk

// Novel phase1 tests: Invalid self-heal (single-flight re-register +
// retry once, no identity rotation), BookDetail / BookDirectory(md5
// echo) / NovelBookComments / NovelChapterComments over a stub
// transport. No live network.

import (
	"bytes"
	"compress/gzip"
	"context"
	"crypto/aes"
	"crypto/cipher"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

// --- chapter crypto fixtures (mirror internal/protocol/crypt.go) ---

const testFixedKeyHex = "ac25c67ddd8f38c1b37a2348828e222e"
const testContentKeyHex = "00112233445566778899AABBCCDDEEFF"

func wrapForTest(t *testing.T, plain []byte, keyHex string) string {
	t.Helper()
	key, err := hex.DecodeString(keyHex)
	if err != nil {
		t.Fatal(err)
	}
	iv := []byte("0123456789abcdef")
	pad := aes.BlockSize - len(plain)%aes.BlockSize
	padded := append(append([]byte{}, plain...), bytes.Repeat([]byte{byte(pad)}, pad)...)
	block, err := aes.NewCipher(key)
	if err != nil {
		t.Fatal(err)
	}
	ct := make([]byte, len(padded))
	cipher.NewCBCEncrypter(block, iv).CryptBlocks(ct, padded)
	return base64.StdEncoding.EncodeToString(append(append([]byte{}, iv...), ct...))
}

func registerKeyBody(t *testing.T, contentKeyHex string) []byte {
	t.Helper()
	keyBytes, err := hex.DecodeString(contentKeyHex)
	if err != nil {
		t.Fatal(err)
	}
	return []byte(fmt.Sprintf(`{"code":0,"message":"SUCCESS","data":{"key":%q,"keyver":1}}`,
		wrapForTest(t, keyBytes, testFixedKeyHex)))
}

func chapterBody(t *testing.T, html string) []byte {
	t.Helper()
	var buf bytes.Buffer
	gz := gzip.NewWriter(&buf)
	if _, err := gz.Write([]byte(html)); err != nil {
		t.Fatal(err)
	}
	if err := gz.Close(); err != nil {
		t.Fatal(err)
	}
	return []byte(fmt.Sprintf(`{"code":0,"message":"SUCCESS","data":{"title":"第一章","content":%q,`+
		`"crypt_status":0,"compress_status":1,"free_para_nums":2,"paragraphs_num":2,"key_version":1,`+
		`"author_speak":"作者的话","novel_data":{"pre_item_id":"1001","next_item_id":"1003","order":2,"real_chapter_order":2,"progress_rate":0.5}}}`,
		wrapForTest(t, buf.Bytes(), testContentKeyHex)))
}

const invalidChapterBody = `{"code":0,"message":"SUCCESS","data":{"title":"第一章","content":"Invalid","crypt_status":2}}`

type novelStub struct {
	mu        sync.Mutex
	registers int
	fulls     int
	urls      []string
	handler   func(stub *novelStub, req *Request) (*Response, error)
}

func (s *novelStub) Do(_ context.Context, req *Request) (*Response, error) {
	s.mu.Lock()
	s.urls = append(s.urls, req.URL)
	if strings.Contains(req.URL, "/reading/crypt/registerkey") {
		s.registers++
	}
	if strings.Contains(req.URL, "/reading/reader/full/") {
		s.fulls++
	}
	s.mu.Unlock()
	return s.handler(s, req)
}

func (s *novelStub) counts() (registers, fulls int) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.registers, s.fulls
}

type novelLogCapture struct {
	mu    sync.Mutex
	lines []string
}

func (l *novelLogCapture) Printf(format string, args ...any) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.lines = append(l.lines, fmt.Sprintf(format, args...))
}

func (l *novelLogCapture) joined() string {
	l.mu.Lock()
	defer l.mu.Unlock()
	return strings.Join(l.lines, "\n")
}

func novelTestClient(t *testing.T, stub *novelStub) (*Client, *novelLogCapture) {
	t.Helper()
	logs := &novelLogCapture{}
	c, err := NewClient(Options{
		Transport:    stub,
		ProfileStore: &identityTestStore{p: legacyProfile()},
		APIOrigin:    "https://example.invalid",
		Logger:       logs,
	})
	if err != nil {
		t.Fatal(err)
	}
	return c, logs
}

func okBody(body []byte) (*Response, error) {
	return &Response{StatusCode: 200, Headers: map[string]string{}, Body: body}, nil
}

const testBookID = "6497813467410467854"
const testItemID = "6497845407140282893"

func TestChapterContentInvalidSelfHeal(t *testing.T) {
	stub := &novelStub{handler: func(s *novelStub, req *Request) (*Response, error) {
		if strings.Contains(req.URL, "registerkey") {
			return okBody(registerKeyBody(t, testContentKeyHex))
		}
		_, fulls := s.counts()
		if fulls == 1 {
			return okBody([]byte(invalidChapterBody))
		}
		return okBody(chapterBody(t, "<article><blk>第一段</blk><blk>第二段</blk></article>"))
	}}
	c, logs := novelTestClient(t, stub)
	content, err := c.ChapterContent(context.Background(), testBookID, testItemID)
	if err != nil {
		t.Fatal(err)
	}
	if len(content.Paragraphs) != 2 || content.AuthorSpeak != "作者的话" ||
		content.NextItemID != "1003" || content.FreeParaCount != 2 || content.ParaCount != 2 {
		t.Fatalf("content = %+v", content)
	}
	registers, fulls := stub.counts()
	if registers != 2 || fulls != 2 {
		t.Fatalf("registers=%d fulls=%d, want 2/2 (initial + one heal)", registers, fulls)
	}
	if !strings.Contains(logs.joined(), "novel chapter_content_heal") ||
		!strings.Contains(logs.joined(), "result=ok") {
		t.Fatalf("heal log missing:\n%s", logs.joined())
	}
}

func TestChapterContentStillInvalidLockedNoRotation(t *testing.T) {
	stub := &novelStub{handler: func(s *novelStub, req *Request) (*Response, error) {
		if strings.Contains(req.URL, "registerkey") {
			return okBody(registerKeyBody(t, testContentKeyHex))
		}
		return okBody([]byte(invalidChapterBody))
	}}
	c, _ := novelTestClient(t, stub)
	genBefore := c.identityGeneration()
	_, err := c.ChapterContent(context.Background(), testBookID, testItemID)
	if !errors.Is(err, ErrContentLocked) {
		t.Fatalf("err = %v, want ErrContentLocked", err)
	}
	registers, fulls := stub.counts()
	if registers != 2 || fulls != 2 {
		t.Fatalf("registers=%d fulls=%d, want exactly one heal retry (2/2)", registers, fulls)
	}
	if c.identityGeneration() != genBefore {
		t.Fatal("Invalid must never rotate identity")
	}
	if _, _, counts := classifyIdentityFailure(ErrContentLocked, identityPolicyCore); counts {
		t.Fatal("ErrContentLocked must not count as identity failure")
	}
}

func TestChapterContentConcurrentSingleFlightRegister(t *testing.T) {
	stub := &novelStub{handler: func(s *novelStub, req *Request) (*Response, error) {
		if strings.Contains(req.URL, "registerkey") {
			time.Sleep(60 * time.Millisecond)
			return okBody(registerKeyBody(t, testContentKeyHex))
		}
		return okBody(chapterBody(t, "<article><blk>段</blk></article>"))
	}}
	c, _ := novelTestClient(t, stub)
	var wg sync.WaitGroup
	errs := make([]error, 3)
	for i := range errs {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			_, errs[i] = c.ChapterContent(context.Background(), testBookID, testItemID)
		}(i)
	}
	wg.Wait()
	for i, err := range errs {
		if err != nil {
			t.Fatalf("caller %d: %v", i, err)
		}
	}
	registers, _ := stub.counts()
	if registers != 1 {
		t.Fatalf("registers=%d, want single-flight 1", registers)
	}
}

func TestChapterContentDecryptFailureSharesHealBudget(t *testing.T) {
	// First registration hands back a wrong key; heal re-register
	// returns the right one. Same one-retry budget as Invalid.
	stub := &novelStub{handler: func(s *novelStub, req *Request) (*Response, error) {
		if strings.Contains(req.URL, "registerkey") {
			registers, _ := s.counts()
			if registers == 1 {
				return okBody(registerKeyBody(t, "FFEEDDCCBBAA99887766554433221100"))
			}
			return okBody(registerKeyBody(t, testContentKeyHex))
		}
		return okBody(chapterBody(t, "<article><blk>段</blk></article>"))
	}}
	c, _ := novelTestClient(t, stub)
	content, err := c.ChapterContent(context.Background(), testBookID, testItemID)
	if err != nil {
		t.Fatal(err)
	}
	if len(content.Paragraphs) != 1 {
		t.Fatalf("paragraphs = %v", content.Paragraphs)
	}
	registers, fulls := stub.counts()
	if registers != 2 || fulls != 2 {
		t.Fatalf("registers=%d fulls=%d, want 2/2", registers, fulls)
	}
}

func TestChapterContentPlaintextDegrade(t *testing.T) {
	stub := &novelStub{handler: func(s *novelStub, req *Request) (*Response, error) {
		if strings.Contains(req.URL, "registerkey") {
			return okBody([]byte(`{"code":500003,"message":"DEGRADE_NONEED_CRYPT","data":{}}`))
		}
		return okBody([]byte(`{"code":0,"data":{"title":"第一章","content":"<article><blk>明文段</blk></article>","crypt_status":0}}`))
	}}
	c, logs := novelTestClient(t, stub)
	content, err := c.ChapterContent(context.Background(), testBookID, testItemID)
	if err != nil {
		t.Fatal(err)
	}
	if len(content.Paragraphs) != 1 || content.Paragraphs[0] != "明文段" {
		t.Fatalf("paragraphs = %v", content.Paragraphs)
	}
	if !strings.Contains(logs.joined(), "degrade_no_crypt") {
		t.Fatalf("degrade log missing:\n%s", logs.joined())
	}
}

func TestChapterContentIdentityGenChangeRestarts(t *testing.T) {
	var bumped atomic.Bool
	var client *Client
	stub := &novelStub{handler: func(s *novelStub, req *Request) (*Response, error) {
		if strings.Contains(req.URL, "registerkey") {
			return okBody(registerKeyBody(t, testContentKeyHex))
		}
		if bumped.CompareAndSwap(false, true) && client != nil {
			client.identityGen.Add(1) // simulate rotation mid-flight
		}
		return okBody(chapterBody(t, "<article><blk>段</blk></article>"))
	}}
	c, _ := novelTestClient(t, stub)
	client = c
	if _, err := c.ChapterContent(context.Background(), testBookID, testItemID); err != nil {
		t.Fatal(err)
	}
	_, fulls := stub.counts()
	if fulls != 2 {
		t.Fatalf("fulls=%d, want restart once after gen change (2)", fulls)
	}
}

func TestBookDetailDirectoryComments(t *testing.T) {
	stub := &novelStub{handler: func(s *novelStub, req *Request) (*Response, error) {
		switch {
		case strings.Contains(req.URL, "/reading/bookapi/detail/v1/"):
			return okBody([]byte(`{"code":0,"data":{"book_id":"` + testBookID + `","book_name":"风月不相关",` +
				`"author":"白鹭成双","author_id":"1234567890123456789","abstract":"简介","thumb_url":"https://example.invalid/c.jpg",` +
				`"category":"古代言情","complete_category":"女生/古代言情","tags":"古代言情,古色古香","serial_count":"209",` +
				`"word_number":"606599","read_count":"1680","read_count_all":"457489","score":"9.1",` +
				`"first_chapter_item_id":"` + testItemID + `","first_chapter_title":"第1章","total_price":"2660","tones":"4,1,5"}}`))
		case strings.Contains(req.URL, "/reading/bookapi/directory/all_items/v1/"):
			if strings.Contains(req.URL, "item_data_list_md5=abc123") {
				return okBody([]byte(`{"code":0,"data":{"book_info":{"book_id":"` + testBookID + `","book_name":"风月不相关"},` +
					`"item_data_list":null,"catalog_data":null,"field_cache_status":{` +
					`"book_info":{"hit":false,"md5":"b2"},"catalog_data":{"hit":true},"item_data_list":{"hit":true}}}}`))
			}
			return okBody([]byte(`{"code":0,"data":{"book_info":{"book_id":"` + testBookID + `","book_name":"风月不相关"},` +
				`"item_data_list":[{"item_id":"` + testItemID + `","title":"第1章 断裂的红绸","volume_name":"分卷",` +
				`"chapter_word_number":2948,"content_md5":"md5a","version":"v1_1_x","first_pass_time":1516453715,` +
				`"chapter_type":"0","is_review":false}],"catalog_data":null,"field_cache_status":{` +
				`"book_info":{"hit":false,"md5":"b1"},"catalog_data":{"hit":false,"md5":"c1"},"item_data_list":{"hit":false,"md5":"abc123"}}}}`))
		case strings.Contains(req.URL, "/reading/ugc/novel_comment/book/v1/"):
			return okBody([]byte(`{"code":0,"data":{"comment":[{"comment_id":"111","group_id":"` + testBookID + `",` +
				`"book_id":"` + testBookID + `","text":"好看","score":8,"digg_count":53,"reply_count":1,` +
				`"create_timestamp":1739011508,"user_info":{"user_id":"500986993708296","user_name":"读者甲"},` +
				`"detail_reply_list":[{"reply_id":"222","text":"同意","digg_count":5,"user_info":{"user_name":"读者乙"}}]}],` +
				`"comment_cnt":1141,"score_cnt":1142,"has_more":true,"next_offset":10,"context":"1142人点评"}}`))
		case strings.Contains(req.URL, "/reading/ugc/novel_comment/item/v1/"):
			return okBody([]byte(`{"code":0,"data":{"comment":[],"comment_cnt":3,"has_more":false,"next_offset":3}}`))
		}
		return okBody([]byte(`{"code":0,"data":{}}`))
	}}
	c, logs := novelTestClient(t, stub)
	ctx := context.Background()

	detail, err := c.BookDetail(ctx, testBookID)
	if err != nil {
		t.Fatal(err)
	}
	if detail.Title != "风月不相关" || detail.SerialCount != 209 || detail.WordNumber != 606599 ||
		detail.Score != 9.1 || len(detail.Tags) != 2 || len(detail.Tones) != 3 || detail.TotalPrice != 2660 {
		t.Fatalf("detail = %+v", detail)
	}

	dir, err := c.BookDirectory(ctx, testBookID, BookDirectoryOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if len(dir.Chapters) != 1 || dir.Chapters[0].Version != "v1_1_x" || dir.ItemListMD5 != "abc123" || dir.ItemListHit {
		t.Fatalf("dir = %+v", dir)
	}
	dir2, err := c.BookDirectory(ctx, testBookID, BookDirectoryOptions{
		BookInfoMD5: dir.BookInfoMD5, CatalogMD5: dir.CatalogMD5, ItemListMD5: dir.ItemListMD5,
	})
	if err != nil {
		t.Fatal(err)
	}
	if !dir2.ItemListHit || !dir2.CatalogHit || len(dir2.Chapters) != 0 || dir2.Book == nil {
		t.Fatalf("dir2 (md5 echo hit) = %+v", dir2)
	}

	page, err := c.NovelBookComments(ctx, testBookID, NovelCommentOptions{Offset: 0, Count: 10})
	if err != nil {
		t.Fatal(err)
	}
	if len(page.Items) != 1 || page.Items[0].Score != 8 || len(page.Items[0].Replies) != 1 ||
		page.Total != 1141 || page.ScoreCount != 1142 || !page.HasMore || page.NextOffset != 10 {
		t.Fatalf("page = %+v", page)
	}
	chapterPage, err := c.NovelChapterComments(ctx, testBookID, testItemID, NovelCommentOptions{})
	if err != nil {
		t.Fatal(err)
	}
	if chapterPage.Total != 3 || chapterPage.HasMore {
		t.Fatalf("chapterPage = %+v", chapterPage)
	}
	for _, want := range []string{"novel book_detail", "novel book_directory", "hit_items=true", "novel novel_comment_book", "novel novel_comment_item"} {
		if !strings.Contains(logs.joined(), want) {
			t.Fatalf("log %q missing:\n%s", want, logs.joined())
		}
	}
	// 小说社区评论读必须呈现 aid=1967（8662 下昵称/头像被服务端
	// 打码成「用户+数字」+默认头像，2026-12-26 实测）；详情等
	// 其余小说读仍是红果 aid=8662。
	for _, u := range stub.urls {
		switch {
		case strings.Contains(u, "/reading/ugc/novel_comment/"):
			if !strings.Contains(u, "aid=1967") {
				t.Fatalf("novel comment url missing aid=1967: %s", u)
			}
		case strings.Contains(u, "/reading/bookapi/detail/"):
			if !strings.Contains(u, "aid=8662") {
				t.Fatalf("book detail url missing aid=8662: %s", u)
			}
		}
	}
}
