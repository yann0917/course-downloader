// Package vistopia 是看理想的接口实现。
//
// 和樊登读书不同，这里的响应是普通 JSON，令牌以 api_token 查询参数带上。
package vistopia

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"github.com/go-resty/resty/v2"

	"github.com/yann0917/course-downloader/internal/config"
)

// 上游接口地址。
const (
	apiLogin           = "/api/v1/auth/post-register-login"
	apiLoginByPassword = "/api/v1/auth/post-login"
	apiSmsCode         = "/api/v1/services/sms-code"
	apiUserProfile     = "/api/v1/user/profile"

	apiClassList        = "/api/v1/class/list"
	apiClassContentList = "/api/v1/class/content"
	apiArticleList      = "/api/v1/content/article_list"
	apiContentDetail    = "/api/v1/content/content-show/{content_id}"
	apiArticleDetail    = "/api/v1/reader/section-detail"
)

const (
	baseURL   = "https://www.vistopia.com.cn"
	userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 11_1_0) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/87.0.4280.88 Safari/537.36"
)

// Client 是看理想的接口客户端。
type Client struct {
	http *resty.Client
}

// NewClient 创建一个接口客户端。
func NewClient() *Client {
	c := resty.New()
	c.SetBaseURL(baseURL).
		SetHeader("Device-Type", "web").
		SetHeader("User-Agent", userAgent)
	return &Client{http: c}
}

// Token 返回当前保存的登录令牌。
func (c *Client) Token() string {
	return config.Token(config.Vistopia)
}

// Response 是上游统一响应信封。
type Response struct {
	Status  string          `json:"status"` // "success"
	Data    json.RawMessage `json:"data"`
	Code    int             `json:"code,omitempty"`
	Message string          `json:"message,omitempty"`
}

func (r *Response) isSuccess() bool {
	return r.Status == "success"
}

// checkStatus 把上游常见的错误状态码翻译成错误。
func checkStatus(resp *resty.Response, err error) ([]byte, error) {
	if err != nil {
		return nil, err
	}
	switch resp.StatusCode() {
	case http.StatusNotFound:
		return nil, errors.New("404 NotFound")
	case http.StatusBadRequest:
		return nil, errors.New("400 BadRequest")
	case http.StatusUnauthorized:
		return nil, errors.New("401 Unauthorized")
	case 496:
		return nil, errors.New("496 NoCertificate")
	}
	if resp.StatusCode() < 200 || resp.StatusCode() >= 300 {
		return nil, fmt.Errorf("上游返回状态码 %d", resp.StatusCode())
	}
	return resp.Body(), nil
}

// parseResponse 解析响应并把 data 部分解析到 v。
func parseResponse(body []byte, v any) error {
	var result Response
	if err := json.Unmarshal(body, &result); err != nil {
		return fmt.Errorf("响应解析失败: %w", err)
	}
	if !result.isSuccess() {
		return fmt.Errorf("服务异常，请稍后重试。errMsg:%s", result.Message)
	}
	if len(result.Data) == 0 {
		return nil
	}
	return json.Unmarshal(result.Data, v)
}

// LoginByPassword 用手机号和密码登录。
func (c *Client) LoginByPassword(phone, password string) (UserProfile, error) {
	var user UserProfile
	resp, err := c.http.R().
		SetHeader("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8").
		SetHeader("Device-Type", "web").
		SetHeader("User-Agent", userAgent).
		SetFormData(map[string]string{
			"phone":     phone,
			"password":  password,
			"area_code": "86",
			"req_time":  strconv.FormatInt(time.Now().Unix(), 10),
		}).
		Post(apiLoginByPassword)
	body, err := checkStatus(resp, err)
	if err != nil {
		return user, err
	}
	return user, parseResponse(body, &user)
}

// LoginByPhone 用手机号和验证码登录。
func (c *Client) LoginByPhone(phone, code string) (UserProfile, error) {
	var user UserProfile
	resp, err := c.http.R().
		SetHeader("Content-Type", "application/json; charset=UTF-8").
		SetHeader("x-dushu-app-plt", "14").
		SetHeader("x-dushu-app-ver", "1.0.0").
		SetHeader("User-Agent", userAgent).
		SetFormData(map[string]string{
			"phone":      phone,
			"code":       code,
			"area_code":  "86",
			"invite_id":  "",
			"invite_src": "",
		}).
		Post(apiLogin)
	body, err := checkStatus(resp, err)
	if err != nil {
		return user, err
	}
	return user, parseResponse(body, &user)
}

// SmsCode 给手机号发验证码。
func (c *Client) SmsCode(phone string) error {
	resp, err := c.http.R().
		SetHeader("Content-Type", "application/x-www-form-urlencoded; charset=UTF-8").
		SetHeader("Device-Type", "web").
		SetHeader("User-Agent", userAgent).
		SetFormData(map[string]string{
			"phone":     phone,
			"area_code": "86",
			"type":      "login_or_register",
		}).
		Post(apiSmsCode)
	body, err := checkStatus(resp, err)
	if err != nil {
		return err
	}
	var result Response
	return parseResponse(body, &result)
}

// GetUserProfile 取用户资料。
func (c *Client) GetUserProfile() (UserProfile, error) {
	var user UserProfile
	resp, err := c.http.R().
		SetQueryParam("api_token", c.Token()).
		Get(apiUserProfile)
	body, err := checkStatus(resp, err)
	if err != nil {
		return user, err
	}
	return user, parseResponse(body, &user)
}

// GetClassList 取专栏列表。
func (c *Client) GetClassList() ([]Class, error) {
	var list []Class
	resp, err := c.http.R().Get(apiClassList)
	body, err := checkStatus(resp, err)
	if err != nil {
		return nil, err
	}
	return list, parseResponse(body, &list)
}

// GetContentList 取一页课程。sort 是 1-上新，2-热门。
func (c *Client) GetContentList(classID, sort string, page int) (ContentListResp, error) {
	var list ContentListResp
	if sort == "" {
		sort = "1"
	}
	resp, err := c.http.R().
		SetQueryParam("api_token", c.Token()).
		SetQueryParam("class_id", classID).
		SetQueryParam("sort", sort).
		SetQueryParam("page", strconv.Itoa(page)).
		Get(apiClassContentList)
	body, err := checkStatus(resp, err)
	if err != nil {
		return list, err
	}
	return list, parseResponse(body, &list)
}

// GetContentDetail 取课程详情。
func (c *Client) GetContentDetail(contentID string) (Content, error) {
	var detail Content
	resp, err := c.http.R().
		SetPathParam("content_id", contentID).
		SetQueryParam("api_token", c.Token()).
		SetQueryParam("content_channel", "").
		Get(apiContentDetail)
	body, err := checkStatus(resp, err)
	if err != nil {
		return detail, err
	}
	return detail, parseResponse(body, &detail)
}

// GetArticleList 取一节课的列表。
func (c *Client) GetArticleList(contentID string) (ArticleListResp, error) {
	var list ArticleListResp
	resp, err := c.http.R().
		SetQueryParam("api_token", c.Token()).
		SetQueryParam("content_id", contentID).
		SetQueryParam("count", "1001").
		Get(apiArticleList)
	body, err := checkStatus(resp, err)
	if err != nil {
		return list, err
	}
	return list, parseResponse(body, &list)
}

// GetArticleDetail 取一节课的正文。
func (c *Client) GetArticleDetail(articleID string) (SectionDetail, error) {
	var detail SectionDetail
	resp, err := c.http.R().
		SetQueryParam("api_token", c.Token()).
		SetQueryParam("article_id", articleID).
		SetQueryParam("share_uid", "").
		Get(apiArticleDetail)
	body, err := checkStatus(resp, err)
	if err != nil {
		return detail, err
	}
	return detail, parseResponse(body, &detail)
}
