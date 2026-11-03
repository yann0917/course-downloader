package fs

// 樊登读书接口的数据结构。字段和 json 标签都按上游原样，改动会影响解析。

// Category 全部分类。
type Category struct {
	BusinessName string `json:"businessName"`
	BusinessType int    `json:"businessType"`
	BusinessZone int    `json:"businessZone"`
	Sort         int    `json:"sort"`
	Cates        []Cate `json:"cates"`
	Years        []Year `json:"years"`
}

// Cate 是分类下的子分类。
type Cate struct {
	CateIds []int  `json:"cateIds"`
	Id      int    `json:"id"`
	Name    string `json:"name"`
}

// Year 是年份筛选项。
type Year struct {
	Year     int    `json:"year"`
	YearName string `json:"yearName"`
}

// ClassifyBook 是列表里的一本书。
type ClassifyBook struct {
	BookId         int    `json:"bookId"`
	BusinessType   int    `json:"businessType"`
	CoverImg       string `json:"coverImg"`
	PlayCount      int    `json:"playCount"`
	PublishTime    int64  `json:"publishTime"`
	Score          string `json:"score"`
	SpeakerName    string `json:"speakerName"`
	Summary        string `json:"summary"`
	Title          string `json:"title"`
	WatermarkImage string `json:"watermarkImage"`
}

// Author 是书的作者。
type Author struct {
	Name    string   `json:"name"`
	Summary string   `json:"summary"`
	Tags    []string `json:"tags"`
}

// Article 是书的解读模块：文稿、思维导图等。
type Article struct {
	FragmentId       int    `json:"fragmentId"`
	FragmentIdEncode string `json:"fragmentIdEncode"`
	ModuleCode       string `json:"moduleCode"`
	ModuleImg1       string `json:"moduleImg1"`
	ModuleName       string `json:"moduleName"`
	Op               string `json:"op"`
	ShowFlag         int    `json:"showFlag"`
	Tid              int    `json:"tid"`
	TransId          int    `json:"transId"`
	Type             int    `json:"type"`
	View             string `json:"view"`
}

// BarPoint 是音频里的一个时间点，也就是书的章节。
type BarPoint struct {
	Description string `json:"description"`
	Time        int    `json:"time"`
}

// AudioInfo 是音频或视频的信息。
type AudioInfo struct {
	Duration                 int    `json:"duration"`
	FragmentId               int    `json:"fragmentId"`
	MediaCoverUrl            string `json:"mediaCoverUrl"`
	MediaFilesize            int    `json:"mediaFilesize"`
	MediaUrl                 string `json:"mediaUrl"`
	TrialCompletedButtonText string `json:"trialCompletedButtonText"`
	TrialCompletedText       string `json:"trialCompletedText"`
	TrialDuration            int    `json:"trialDuration"`
}

// Speaker 是讲者。
type Speaker struct {
	BookNum         int    `json:"bookNum"`
	Crypto          string `json:"crypto"`
	HeadImageRawUrl string `json:"headImageRawUrl"`
	Id              string `json:"id"`
	Name            string `json:"name"`
	OldId           string `json:"oldId"`
	ReadCount       int    `json:"readCount"`
	Summary         string `json:"summary"`
	Type            int    `json:"type"`
	UserId          int    `json:"userId"`
	HeaderImageUrl  string `json:"headerImageUrl"`
}

// BookInfo 是书的基本信息。
type BookInfo struct {
	BookId         int    `json:"bookId"`
	BusinessType   int    `json:"businessType"`
	CoverImg       string `json:"coverImg"`
	PlayCount      int    `json:"playCount"`
	PublishTime    int64  `json:"publishTime"`
	Score          string `json:"score"`
	SpeakerName    string `json:"speakerName"`
	Summary        string `json:"summary"`
	Title          string `json:"title"`
	WatermarkImage string `json:"watermarkImage"`
}

// BookContent 是书的详情。
type BookContent struct {
	Acquire struct {
		Intros []string `json:"intros"`
		Title  string   `json:"title"`
	} `json:"acquire"`
	BizObjectCode string `json:"bizObjectCode"`
	BookRights    struct {
		Free      bool `json:"free"`
		RightType int  `json:"rightType"`
		Trial     bool `json:"trial"`
	} `json:"bookRights"`

	Authors           []Author      `json:"authors"`
	BarPoints         []BarPoint    `json:"barPoints"`
	Articles          []Article     `json:"articles"`
	AudioInfo         AudioInfo     `json:"audioInfo"`
	VideoInfo         AudioInfo     `json:"videoInfo"`
	BookComponent     BookComponent `json:"bookComponent"`
	BookInfo          BookInfo      `json:"bookInfo"`
	BusinessIntroduce string        `json:"businessIntroduce"`
	BusinessType      int           `json:"businessType"`
	CommentCount      int           `json:"commentCount"`
	CpsTitle          string        `json:"cpsTitle"`
	Content           string        `json:"content"` // 富文本内容
	Extract           struct {
		Infos []struct {
			Intro string `json:"intro"`
		} `json:"infos"`
	} `json:"extract"`
	FragmentId         int         `json:"fragmentId"`
	Free               bool        `json:"free"`
	HasBought          bool        `json:"hasBought"`
	IsFavorite         bool        `json:"isFavorite"`
	ListenMinute       int         `json:"listenMinute"`
	MemberOnly         bool        `json:"memberOnly"`
	RecommendBook      []BookInfo  `json:"recommendBook"`
	RecommendVO        RecommendVO `json:"recommendVO"`
	RightType          int         `json:"rightType"`
	ShowFrequency      int         `json:"showFrequency"`
	ShowVideo          bool        `json:"showVideo"`
	Speakers           []Speaker   `json:"speakers"`
	Trial              bool        `json:"trial"`
	Type               int         `json:"type"`
	UserCompletedCount int         `json:"userCompletedCount"`
}

// BookComponent 是书的扩展信息。
type BookComponent struct {
	CompAbstract string `json:"compAbstract"`
	CompBanner   string `json:"compBanner"`
	CompComment  string `json:"compComment"`
}

// RecommendVO 是推荐位信息。
type RecommendVO struct {
	RecommendInfo string `json:"recommendInfo"`
	RecommendName string `json:"recommendName"`
}

// Course 是列表里的一门课。
type Course struct {
	BizType        int    `json:"bizType"`
	CourseId       int    `json:"courseId"`
	HasBuy         int    `json:"hasBuy"`
	Introduct      string `json:"introduct"`
	PicUrl         string `json:"picUrl"`
	PlayCount      int    `json:"playCount"`
	PublishTime    int64  `json:"publishTime"`
	SpeakerName    string `json:"speakerName"`
	Title          string `json:"title"`
	TotalPublishNo int    `json:"totalPublishNo"`
	WatermarkImage string `json:"watermarkImage"`
}

// CourseInfo 是课程的详情。
type CourseInfo struct {
	AlbumCoverUrl  string `json:"albumCoverUrl"`
	Author         string `json:"author"`
	AuthorIntro    string `json:"authorIntro"`
	BizType        int    `json:"bizType"`
	CategoryName   string `json:"categoryName"`
	CategoryNo     int    `json:"categoryNo"`
	CategoryNoList []int  `json:"categoryNoList"`
	CoverImage     string `json:"coverImage"`
	Disabled       bool   `json:"disabled"`
	HasBought      bool   `json:"hasBought"`
	Id             int    `json:"id"`
	ImageText      string `json:"imageText"`
	OriginalPrice  string `json:"originalPrice"`
	PublishedCount int    `json:"publishedCount"`
	ReadCount      int    `json:"readCount"`
	ReadCountTotal int    `json:"readCountTotal"`
	SellPrice      string `json:"sellPrice"`
	ShareLink      string `json:"shareLink"`
	ShowType       int    `json:"showType"`
	SubTitle       string `json:"subTitle"`
	Title          string `json:"title"`
	TotalPublishNo int    `json:"totalPublishNo"`
	Type           int    `json:"type"`
	UnlockNum      int    `json:"unlockNum"`
}

// ChapterInfo 是节目的分辑信息。
type ChapterInfo struct {
	ChapterId   int    `json:"chapterId"`
	ChapterName string `json:"chapterName"`
	ChapterSeq  int    `json:"chapterSeq"`
	ProgramNum  int    `json:"programNum"`
}

// Program 是课程里的一节节目。
type Program struct {
	AlbumId           int          `json:"albumId"`
	AlbumName         string       `json:"albumName"`
	AudioUrl          string       `json:"audioUrl"`
	ChapterInfo       *ChapterInfo `json:"chapterInfo,omitempty"`
	Duration          int          `json:"duration"`
	Finished          int          `json:"finished"`
	FragmentId        int          `json:"fragmentId"`
	Free              bool         `json:"free"`
	Id                int          `json:"id"`
	IsLimitedTimeFree bool         `json:"isLimitedTimeFree"`
	MediaFilesize     int          `json:"mediaFilesize"`
	PublishTime       int64        `json:"publishTime"`
	ReadCount         int          `json:"readCount"`
	Seq               string       `json:"seq"`
	ShowType          int          `json:"showType"`
	Title             string       `json:"title"`
	TitleImageUrl     string       `json:"titleImageUrl"`
	TopFlag           int          `json:"topFlag"`
	Trial             bool         `json:"trial"`
	Unlock            bool         `json:"unlock"`
	UnlockType        int          `json:"unlockType,omitempty"`
	VideoFragmentId   int          `json:"videoFragmentId"`
}

// ProgramAudioInfo 是节目的音频信息。
type ProgramAudioInfo struct {
	Duration      int    `json:"duration"`
	FragmentId    int    `json:"fragmentId"`
	MediaFilesize int    `json:"mediaFilesize"`
	MediaUrl      string `json:"mediaUrl"`
}

// ProgramVideoInfo 是节目的视频信息。
type ProgramVideoInfo struct {
	Duration      int    `json:"duration"`
	FragmentId    int    `json:"fragmentId"`
	MediaFilesize int    `json:"mediaFilesize"`
	MediaUrl      string `json:"mediaUrl"`
}

// ProgramDetail 是节目的详情，下载视频时用。
type ProgramDetail struct {
	AlbumAuthorName string           `json:"albumAuthorName"`
	AlbumCoverUrl   string           `json:"albumCoverUrl"`
	AlbumId         int              `json:"albumId"`
	AlbumName       string           `json:"albumName"`
	AudioInfo       ProgramAudioInfo `json:"audioInfo"`
	AuthorName      string           `json:"authorName"`
	Content         string           `json:"content"`
	CourseTitle     string           `json:"courseTitle"`
	Duration        int              `json:"duration"`
	FragmentId      int              `json:"fragmentId"`
	Free            bool             `json:"free"`
	IsBuyed         bool             `json:"isBuyed"`
	MediaUrls       []string         `json:"mediaUrls"`
	ProgramId       int              `json:"programId"`
	PublishTime     int64            `json:"publishTime"`
	Seq             string           `json:"seq"`
	Title           string           `json:"title"`
	TotalNum        int              `json:"totalNum"`
	TotalPublishNo  int              `json:"totalPublishNo"`
	Trial           bool             `json:"trial"`
	Unlock          bool             `json:"unlock"`
	VideoInfo       ProgramVideoInfo `json:"videoInfo"`
	WatermarkImage  string           `json:"watermarkImage"`
}

// UserInfo 是用户资料。
type UserInfo struct {
	AccountBalance     float64 `json:"accountBalance"`
	AreaCode           string  `json:"areaCode"`
	AvatarUrl          string  `json:"avatarUrl"`
	Belong             string  `json:"belong"`
	BindWeChat         bool    `json:"bindWeChat"`
	CurrentBonus       int     `json:"currentBonus"`
	EncryptedUid       string  `json:"encryptedUid"`
	ExpireTime         int64   `json:"expire_time"`
	FirstLoginTime     int64   `json:"firstLoginTime"`
	Gender             int     `json:"gender"`
	IsTrial            bool    `json:"isTrial"`
	IsTemp             bool    `json:"is_temp"`
	IsVip              bool    `json:"is_vip"`
	Mobile             string  `json:"mobile"`
	Point              int     `json:"point"`
	RegisterSourceName string  `json:"registerSourceName"`
	RegisterTime       int64   `json:"registerTime"`
	StatusInVipCode    int     `json:"statusInVipCode"`
	StatusInVipSwitch  int     `json:"statusInVipSwitch"`
	Uid                int     `json:"uid"`
	UserRoleCode       string  `json:"userRoleCode"`
	UserStatus         int     `json:"userStatus"`
	Username           string  `json:"username"`
	VipBeginTime       int64   `json:"vipBeginTime"`
	Token              string  `json:"token"`
}

// LoginResponse 是登录接口的返回。
type LoginResponse struct {
	AvatarUrl        string `json:"avatarUrl"`
	BeginnerVipPopup struct {
		NeedPopup         bool `json:"needPopup"`
		NeedPopupSevenVIP bool `json:"needPopupSevenVIP"`
	} `json:"beginnerVipPopup"`
	EncryptedUid      string `json:"encryptedUid"`
	FirstLogin        bool   `json:"firstLogin"`
	JoinNewcomerZone  bool   `json:"joinNewcomerZone"`
	NeedPopupSevenVIP bool   `json:"needPopupSevenVIP"`
	NewUser           bool   `json:"newUser"`
	Token             string `json:"token"`
	Uid               int    `json:"uid"`
	Username          string `json:"username"`
}
