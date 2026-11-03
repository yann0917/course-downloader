// Package fs 是樊登读书的接口实现。
//
// 这里的每个请求体都是 AES-ECB 加密后的 base64，每个响应体也同样加密，
// 密钥在设置里配置。
package fs

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/go-resty/resty/v2"

	"github.com/yann0917/course-downloader/internal/aes"
	"github.com/yann0917/course-downloader/internal/config"
	"github.com/yann0917/course-downloader/internal/media"
)

// 上游接口地址。
const (
	apiClassify         = "/fs-webtool/web/index/v100/classify"
	apiLogin            = "/fs-member/user/auth/v100/login"
	apiSendSms          = "/fs-oneid/verifyCode/api/sendSms"
	apiUserInfo         = "/fs-member/user/profile/v100/detail"
	apiClassifyBookList = "/resource-orchestration-system/book/classify/v100/listClassifyBook"
	apiBookContent      = "/fs-webtool/web/book/v101/content"
	apiCourseList       = "/fs-webtool/web/course/v100/courseList"
	apiCourseInfo       = "/fs-webtool/web/course/v100/content"
	apiProgramList      = "/fs-webtool/web/course/v100/programList"
	apiProgramDetail    = "/fs-webtool/web/course/v100/programDetail"
)

const (
	baseURL   = "https://gateway-api.dushu365.com"
	userAgent = "Mozilla/5.0 (Macintosh; Intel Mac OS X 10_15_7) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/127.0.0.0 Safari/537.36"
)

// Client 是樊登读书的接口客户端。
type Client struct {
	http *resty.Client
}

// NewClient 创建一个接口客户端。
func NewClient() *Client {
	headers := map[string]string{
		"Accept":          "application/json, text/plain, */*",
		"Content-Type":    "application/json;charset=UTF-8",
		"User-Agent":      userAgent,
		"Priority":        "u=1, i",
		"reqEntryption":   "AES",
		"X-Dushu-App-Plt": "3",
		"X-Dushu-App-Ver": "1.0.0",
	}
	c := resty.New()
	c.SetBaseURL(baseURL).SetHeaders(headers)
	return &Client{http: c}
}

// Token 返回当前保存的登录令牌。每次都从配置里读，避免登录后还用旧令牌。
func (c *Client) Token() string {
	return config.Token(config.FS)
}

// aesKey 返回配置里的 AES 密钥。
func aesKey() (string, error) {
	key := strings.TrimSpace(config.Get().AESKey)
	if key == "" {
		return "", errors.New("还没配置 AES 密钥，请在「设置」里填入樊登读书的 aeskey")
	}
	if len(key) != 24 && len(key) != 32 {
		return "", fmt.Errorf("AES 密钥长度无效，当前长度 %d，需要 24 或 32", len(key))
	}
	return key, nil
}

// encryptParam 把请求参数加密成 base64。
func encryptParam(param any) (string, error) {
	key, err := aesKey()
	if err != nil {
		return "", err
	}
	data, err := json.Marshal(param)
	if err != nil {
		return "", err
	}
	return aes.EncryptBase64(data, []byte(key))
}

// parseResponse 解密响应并把 data 部分解析到 v。
func parseResponse(body []byte, v any) error {
	key, err := aesKey()
	if err != nil {
		return err
	}
	plain, err := aes.DecryptByBase64(string(body), []byte(key))
	if err != nil {
		return fmt.Errorf("响应解密失败: %w", err)
	}
	var result Response
	if err := json.Unmarshal(plain, &result); err != nil {
		return fmt.Errorf("响应解析失败: %w", err)
	}
	if !result.isSuccess() {
		return fmt.Errorf("服务异常，请稍后重试。errMsg:%s, %s", result.Msg, result.SystemMsg)
	}
	if len(result.Data) == 0 {
		return nil
	}
	return json.Unmarshal(result.Data, v)
}

// Response 是上游统一响应信封。
type Response struct {
	Data       json.RawMessage `json:"data"`
	Msg        string          `json:"msg"`
	Status     string          `json:"status"` // "0000" 表示成功
	SystemMsg  string          `json:"systemMsg"`
	SystemTime int64           `json:"systemTime"`
}

func (r *Response) isSuccess() bool {
	return r.Status == "0000"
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

// 登录相关的请求参数。

type loginByPasswordParam struct {
	Mobile        string `json:"mobile"`
	AuthToken     string `json:"authToken"`
	AreaCode      string `json:"areaCode"`
	AuthType      int    `json:"authType"` // 5
	PromotionInfo struct {
		TrackingSourceId int `json:"trackingSourceId"`
	} `json:"promotionInfo"`
}

type loginByPhoneParam struct {
	Mobile                 string `json:"mobile"`
	VerificationCode       string `json:"verificationCode"`
	AreaCode               string `json:"areaCode"`
	AuthType               int    `json:"authType"` // 4
	VerificationCodeSource string `json:"verificationCodeSource"`
	PromotionInfo          struct {
		TrackingSourceId int `json:"trackingSourceId"`
	} `json:"promotionInfo"`
}

type smsCodeParam struct {
	Mobile   string `json:"mobile"`
	AreaCode string `json:"areaCode"`
	DeviceId string `json:"deviceId"`
}

// LoginByPassword 用手机号和密码登录。
func (c *Client) LoginByPassword(phone, password string) (LoginResponse, error) {
	var user LoginResponse
	param := loginByPasswordParam{
		Mobile:    phone,
		AuthToken: media.Md5(password),
		AreaCode:  "+86",
		AuthType:  5,
	}
	param.PromotionInfo.TrackingSourceId = 43136

	cipher, err := encryptParam(param)
	if err != nil {
		return user, err
	}
	resp, err := c.http.R().
		SetHeader("X-Dushu-App-Plt", "14").
		SetBody(cipher).
		Post(apiLogin)
	body, err := checkStatus(resp, err)
	if err != nil {
		return user, err
	}
	return user, parseResponse(body, &user)
}

// LoginByPhone 用手机号和验证码登录。
func (c *Client) LoginByPhone(phone, code string) (LoginResponse, error) {
	var user LoginResponse
	param := loginByPhoneParam{
		Mobile:                 phone,
		VerificationCode:       code,
		AreaCode:               "+86",
		AuthType:               4,
		VerificationCodeSource: "login",
	}
	param.PromotionInfo.TrackingSourceId = 43136

	cipher, err := encryptParam(param)
	if err != nil {
		return user, err
	}
	resp, err := c.http.R().
		SetHeader("X-Dushu-App-Plt", "14").
		SetBody(cipher).
		Post(apiLogin)
	body, err := checkStatus(resp, err)
	if err != nil {
		return user, err
	}
	return user, parseResponse(body, &user)
}

// SmsCode 给手机号发验证码。
func (c *Client) SmsCode(phone string) error {
	param := smsCodeParam{
		Mobile:   phone,
		AreaCode: "+86",
		DeviceId: "sbeqam9nb2g",
	}
	cipher, err := encryptParam(param)
	if err != nil {
		return err
	}
	resp, err := c.http.R().SetBody(cipher).Post(apiSendSms)
	body, err := checkStatus(resp, err)
	if err != nil {
		return err
	}
	var result Response
	return parseResponse(body, &result)
}

type userInfoParam struct {
	Token                string `json:"token"`
	IncludeBusinessTypes []int  `json:"includeBusinessTypes"`
}

// GetUserInfo 取用户资料。
func (c *Client) GetUserInfo() (UserInfo, error) {
	var user UserInfo
	param := userInfoParam{
		Token:                c.Token(),
		IncludeBusinessTypes: []int{1, 2, 3},
	}
	cipher, err := encryptParam(param)
	if err != nil {
		return user, err
	}
	resp, err := c.http.R().SetBody(cipher).Post(apiUserInfo)
	body, err := checkStatus(resp, err)
	if err != nil {
		return user, err
	}
	return user, parseResponse(body, &user)
}

// BookClassify 取全部分类。
func (c *Client) BookClassify() ([]Category, error) {
	var list []Category
	resp, err := c.http.R().Post(apiClassify)
	body, err := checkStatus(resp, err)
	if err != nil {
		return nil, err
	}
	return list, parseResponse(body, &list)
}

// ClassifyBookParam 是书籍列表的请求参数。
type ClassifyBookParam struct {
	SortType     int   `json:"sortType"`     // 1-最新, 2-最热
	BusinessType int   `json:"businessType"` // 1-樊登讲书, 2-非凡精读, 3-李蕾讲经典, 4-课程, 5-训练营, 6-电子书
	PageNo       int   `json:"pageNo"`       // 页码
	PageSize     int   `json:"pageSize"`     // 每页数量
	ClassifyIds  []int `json:"classifyIds"`  // 分类 ids
	PublishYear  int   `json:"publishYear"`
}

// ClassifyBookList 取书籍列表。
func (c *Client) ClassifyBookList(param ClassifyBookParam) ([]ClassifyBook, error) {
	var list []ClassifyBook
	cipher, err := encryptParam(param)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.R().SetBody(cipher).Post(apiClassifyBookList)
	body, err := checkStatus(resp, err)
	if err != nil {
		return nil, err
	}
	return list, parseResponse(body, &list)
}

type bookContentParam struct {
	BookId     int    `json:"bookId,omitempty"`
	Token      string `json:"token"`
	FragmentId int    `json:"fragmentId,omitempty"`
}

// BookContent 取书的详情。
func (c *Client) BookContent(bookId int) (BookContent, error) {
	var detail BookContent
	param := bookContentParam{BookId: bookId, Token: c.Token()}
	cipher, err := encryptParam(param)
	if err != nil {
		return detail, err
	}
	resp, err := c.http.R().SetBody(cipher).Post(apiBookContent)
	body, err := checkStatus(resp, err)
	if err != nil {
		return detail, err
	}
	return detail, parseResponse(body, &detail)
}

// BookModuleContent 取书里某个模块的内容，比如解读文稿或思维导图。
func (c *Client) BookModuleContent(bookId, fragmentId int) (BookContent, error) {
	var detail BookContent
	param := bookContentParam{BookId: bookId, Token: c.Token(), FragmentId: fragmentId}
	cipher, err := encryptParam(param)
	if err != nil {
		return detail, err
	}
	resp, err := c.http.R().SetBody(cipher).Post(apiBookContent)
	body, err := checkStatus(resp, err)
	if err != nil {
		return detail, err
	}
	return detail, parseResponse(body, &detail)
}

// CourseListParam 是课程列表的请求参数。
type CourseListParam struct {
	SortType     int        `json:"sortType"`
	Platform     int        `json:"platform"`
	BusinessZone int        `json:"businessZone"`
	ClassifyIds  []int      `json:"classifyIds"`
	Page         CoursePage `json:"page"`
}

// CoursePage 是课程列表的分页参数。
type CoursePage struct {
	PageNo   int `json:"pageNo"`
	PageSize int `json:"pageSize"`
}

// CourseList 取课程列表。
func (c *Client) CourseList(param CourseListParam) ([]Course, error) {
	var list []Course
	cipher, err := encryptParam(param)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.R().SetBody(cipher).Post(apiCourseList)
	body, err := checkStatus(resp, err)
	if err != nil {
		return nil, err
	}
	return list, parseResponse(body, &list)
}

type courseInfoParam struct {
	CourseId int `json:"courseId"`
}

// CourseInfo 取课程详情。
func (c *Client) CourseInfo(courseId int) (CourseInfo, error) {
	var detail CourseInfo
	param := courseInfoParam{CourseId: courseId}
	cipher, err := encryptParam(param)
	if err != nil {
		return detail, err
	}
	resp, err := c.http.R().SetBody(cipher).Post(apiCourseInfo)
	body, err := checkStatus(resp, err)
	if err != nil {
		return detail, err
	}
	return detail, parseResponse(body, &detail)
}

type programListParam struct {
	Page     ProgramPage `json:"page"`
	CourseId int         `json:"courseId"`
}

// ProgramPage 是节目列表的分页参数。
type ProgramPage struct {
	PageNo     int `json:"pageNo"`
	PageSize   int `json:"pageSize"`
	TotalCount int `json:"totalCount"`
}

// ProgramList 取课程下的节目列表。
func (c *Client) ProgramList(param programListParam) ([]Program, error) {
	var list []Program
	cipher, err := encryptParam(param)
	if err != nil {
		return nil, err
	}
	resp, err := c.http.R().SetBody(cipher).Post(apiProgramList)
	body, err := checkStatus(resp, err)
	if err != nil {
		return nil, err
	}
	return list, parseResponse(body, &list)
}

type programDetailParam struct {
	AlbumId    int `json:"albumId"`
	ProgramId  int `json:"programId"`
	FragmentId int `json:"fragmentId"`
}

// ProgramDetail 取节目详情，下载视频时用它拿地址。
func (c *Client) ProgramDetail(param programDetailParam) (ProgramDetail, error) {
	var detail ProgramDetail
	cipher, err := encryptParam(param)
	if err != nil {
		return detail, err
	}
	resp, err := c.http.R().SetBody(cipher).Post(apiProgramDetail)
	body, err := checkStatus(resp, err)
	if err != nil {
		return detail, err
	}
	return detail, parseResponse(body, &detail)
}
