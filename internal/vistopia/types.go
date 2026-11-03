package vistopia

// 看理想接口的数据结构。字段和 json 标签都按上游原样。
// 上游把很多数字写成字符串，这里也保持字符串。

// Class 是一个专栏。
type Class struct {
	ClassId    string `json:"class_id"`
	Name       string `json:"name"`
	Type       string `json:"type"`
	SortNumber string `json:"sort_number"`
}

// Catalog 是课程里的一个分辑。
type Catalog struct {
	CatalogId     string `json:"catalog_id"`
	CatalogNumber string `json:"catalog_number"`
	CatalogTitle  string `json:"catalog_title"`
	ArticleCount  string `json:"article_count"`
	VipType       string `json:"vip_type"`
	IsVipFree     string `json:"is_vip_free"`
	AudioIsShow   string `json:"audio_is_show"`
	Audio         string `json:"audio"`
	AudioName     string `json:"audio_name"`
}

// Content 是一门课。
type Content struct {
	ContentId          string    `json:"content_id"`
	AuthorId           string    `json:"author_id"`
	Title              string    `json:"title"`
	BackgroundImg      string    `json:"background_img"`
	SmallBackgroundImg string    `json:"small_background_img"`
	Subtitle           string    `json:"subtitle"`
	Type               string    `json:"type"`
	AuthorIds          string    `json:"author_ids"`
	PromotionPrice     string    `json:"promotion_price"`
	DiscountPrice      string    `json:"discount_price"`
	PromotionDesc      string    `json:"promotion_desc"`
	CompleteClassPrice string    `json:"complete_class_price"`
	IsPromotion        string    `json:"is_promotion"`
	MediaType          string    `json:"media_type"`
	IsPresell          string    `json:"is_presell"`
	IsVipFree          string    `json:"is_vip_free"`
	IsVipOnly          string    `json:"is_vip_only"`
	DataType           string    `json:"data_type"`
	MonthSale          string    `json:"month_sale"`
	OnlineDate         string    `json:"online_date"`
	ArticleUpdateTime  string    `json:"article_update_time"`
	OnlineStatus       string    `json:"online_status"`
	VideoPoster        string    `json:"video_poster"`
	ShareUrl           string    `json:"share_url"`
	ContentUrl         string    `json:"content_url"`
	VideoUrl           string    `json:"video_url"`
	MediaTypeEn        string    `json:"media_type_en"`
	VipType            string    `json:"vip_type"`
	IsSubscribed       string    `json:"is_subscribed"`
	IsPurchased        string    `json:"is_purchased"`
	Author             string    `json:"author"`
	IsFriendVip        string    `json:"is_friend_vip"`
	IsLimitedFree      string    `json:"is_limited_free"`
	OriginPrice        string    `json:"origin_price"`
	SalePrice          string    `json:"sale_price"`
	Catalog            []Catalog `json:"catalog"`
}

// ContentListResp 是一页课程列表。
type ContentListResp struct {
	Total       string    `json:"total"`
	PerPage     string    `json:"per_page"`
	CurrentPage string    `json:"current_page"`
	LastPage    string    `json:"last_page"`
	NextPageUrl string    `json:"next_page_url"`
	PrevPageUrl string    `json:"prev_page_url"`
	From        string    `json:"from"`
	To          string    `json:"to"`
	Data        []Content `json:"data"`
}

// Article 是课程里的一节。
type Article struct {
	ArticleId               string      `json:"article_id"`
	ContentId               string      `json:"content_id"`
	CatalogId               string      `json:"catalog_id"`
	Title                   string      `json:"title"`
	SortNumber              string      `json:"sort_number"`
	IsTrial                 string      `json:"is_trial"`
	Duration                string      `json:"duration"`
	DurationStr             string      `json:"duration_str"`
	MediaSize               string      `json:"media_size"`
	VideoPoster             string      `json:"video_poster"`
	Status                  string      `json:"status"`
	CommentCount            string      `json:"comment_count"`
	MediaKeyFullUrl         string      `json:"media_key_full_url"`
	OptionalMediaKeyFullUrl string      `json:"optional_media_key_full_url"`
	ShareUrl                string      `json:"share_url"`
	MediaTypeEn             string      `json:"media_type_en"`
	ContentMediaTypeEn      string      `json:"content_media_type_en"`
	Type                    string      `json:"type"`
	ContentUrl              string      `json:"content_url"`
	SampleMediaFullUrl      interface{} `json:"sample_media_full_url"`
	IsListened              string      `json:"is_listened"`
	ListenPercent           string      `json:"listen_percent"`
	IsFinished              string      `json:"is_finished"`
	VipType                 string      `json:"vip_type"`
	IsVipExpired            string      `json:"is_vip_expired"`
	OldVipType              string      `json:"old_vip_type"`
	IsVipFree               string      `json:"is_vip_free"`
	IsVipOnly               string      `json:"is_vip_only"`
	IsPurchased             string      `json:"is_purchased"`
	IsSubscribed            string      `json:"is_subscribed"`
	IsLimitedFree           string      `json:"is_limited_free"`
}

// ArticleListResp 是一节课的列表。
type ArticleListResp struct {
	ArticleCount string    `json:"article_count"`
	Count        string    `json:"count"`
	PrevCount    string    `json:"prev_count"`
	NextCount    string    `json:"next_count"`
	MinCount     string    `json:"min_count"`
	MaxCount     string    `json:"max_count"`
	ExperUseNum  string    `json:"exper_use_num"`
	ExperNum     string    `json:"exper_num"`
	ArticleList  []Article `json:"article_list"`
}

// SectionDetail 是一节课的详情，正文在 part 里。
type SectionDetail struct {
	ContentId          string        `json:"content_id"`
	Author             string        `json:"author"`
	Avatar             string        `json:"avatar"`
	TextDesc           string        `json:"text_desc"`
	BackgroundImg      string        `json:"background_img"`
	SmallBackgroundImg string        `json:"small_background_img"`
	Title              string        `json:"title"`
	Subtitle           string        `json:"subtitle"`
	CatalogType        string        `json:"catalog_type"`
	Type               string        `json:"type"`
	MediaType          string        `json:"media_type"`
	AuthorId           string        `json:"author_id"`
	AuthorIds          string        `json:"author_ids"`
	IsVipFree          string        `json:"is_vip_free"`
	IsVipOnly          string        `json:"is_vip_only"`
	NiceId             string        `json:"nice_id"`
	IsPurchased        string        `json:"is_purchased"`
	IsSubscribed       string        `json:"is_subscribed"`
	VipType            string        `json:"vip_type"`
	IsLimitedFree      string        `json:"is_limited_free"`
	MediaTypeEn        string        `json:"media_type_en"`
	IsFriendVip        string        `json:"is_friend_vip"`
	LinkUrl            string        `json:"link_url"`
	CatalogId          string        `json:"catalog_id"`
	CatalogNumber      string        `json:"catalog_number"`
	CatalogTitle       string        `json:"catalog_title"`
	Tags               []interface{} `json:"tags"`
	IsCoupon           string        `json:"is_coupon"`
	IsVipExpired       string        `json:"is_vip_expired"`
	OldVipType         string        `json:"old_vip_type"`
	Notify             interface{}   `json:"notify"`
	Part               []Part        `json:"part"`
}

// Part 是一节课的正文段落。
type Part struct {
	ArticleId               string        `json:"article_id"`
	ContentId               string        `json:"content_id"`
	CatalogId               string        `json:"catalog_id"`
	Status                  string        `json:"status"`
	Title                   string        `json:"title"`
	Content                 string        `json:"content"`
	IsTrial                 string        `json:"is_trial"`
	Tag                     string        `json:"tag"`
	MediaType               string        `json:"media_type"`
	ShareDesc               string        `json:"share_desc"`
	UpdateDate              string        `json:"update_date"`
	Duration                string        `json:"duration"`
	DurationStr             string        `json:"duration_str"`
	SortNumber              string        `json:"sort_number"`
	MediaSize               string        `json:"media_size"`
	VideoPoster             string        `json:"video_poster"`
	CommentCount            string        `json:"comment_count"`
	PartId                  string        `json:"part_id"`
	PartAuthor              string        `json:"part_author"`
	UserCollection          interface{}   `json:"user_collection"`
	IsFavorite              string        `json:"is_favorite"`
	Tags                    []interface{} `json:"tags"`
	MediaKeyFullUrl         string        `json:"media_key_full_url"`
	OptionalMediaKeyFullUrl string        `json:"optional_media_key_full_url"`
	ShareUrl                string        `json:"share_url"`
	MediaTypeEn             string        `json:"media_type_en"`
	ContentMediaTypeEn      string        `json:"content_media_type_en"`
	Type                    string        `json:"type"`
	ContentUrl              string        `json:"content_url"`
	MediaFiles              interface{}   `json:"media_files"`
	SampleMediaFullUrl      interface{}   `json:"sample_media_full_url"`
	PlayToken               string        `json:"play_token"`
	IsLogin                 string        `json:"is_login"`
	IsLock                  string        `json:"is_lock"`
	IsExper                 string        `json:"is_exper"`
	IsCutStr                string        `json:"is_cut_str"`
}

// UserProfile 是登录用户。
type UserProfile struct {
	Id            string     `json:"id"`
	OpenId        string     `json:"open_id"`
	H5OpenId      string     `json:"h5_open_id"`
	PcOpenid      string     `json:"pc_openid"`
	Phone         string     `json:"phone"`
	ApiToken      string     `json:"api_token"`
	IsGuest       string     `json:"is_guest"`
	ApiTokenPhone string     `json:"api_token_phone"`
	ApiTokenIpad  string     `json:"api_token_ipad"`
	ApiTokenH5    string     `json:"api_token_h5"`
	NeedBindPhone string     `json:"need_bind_phone"`
	IsPassword    string     `json:"is_password"`
	IsFriendVip   string     `json:"is_friend_vip"`
	VipType       string     `json:"vip_type"`
	UserFile      UserFile   `json:"user_file"`
	UserWxData    UserWxData `json:"user_wx_data"`
	RegisterTime  string     `json:"register_time"`
}

// UserFile 是用户的资料。
type UserFile struct {
	Id                      string      `json:"id"`
	UserId                  string      `json:"user_id"`
	Nickname                string      `json:"nickname"`
	AvatarUrl               string      `json:"avatar_url"`
	Coin                    interface{} `json:"coin"`
	Introduction            string      `json:"introduction"`
	CreatedAt               string      `json:"created_at"`
	IsFriendVip             string      `json:"is_friend_vip"`
	FreeContentCount        string      `json:"free_content_count"`
	ChargeContentCount      string      `json:"charge_content_count"`
	ChargeContentTotalPrice string      `json:"charge_content_total_price"`
	VipType                 string      `json:"vip_type"`
	CommentCount            string      `json:"comment_count"`
	Order20Sum              string      `json:"order_20_sum"`
	EquityTxt               string      `json:"equity_txt"`
	EquityTxtUrl            string      `json:"equity_txt_url"`
	UnreadMessages          string      `json:"unread_messages"`
	BookAccountUrl          string      `json:"book_account_url"`
	BooknoteCount           string      `json:"booknote_count"`
}

// UserWxData 是微信绑定信息。
type UserWxData struct {
	IsBindWx     string `json:"is_bind_wx"`
	IsCanCloseWx string `json:"is_can_close_wx"`
	Avatar       string `json:"avatar"`
	Nickname     string `json:"nickname"`
}
