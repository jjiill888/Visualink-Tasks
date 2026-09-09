package model

import (
	"fmt"
	"time"
)

var shanghaiLoc *time.Location

func init() {
	var err error
	shanghaiLoc, err = time.LoadLocation("Asia/Shanghai")
	if err != nil {
		shanghaiLoc = time.UTC
	}
}

type User struct {
	ID          int64
	Username    string // @mention handle, no spaces allowed
	DisplayName string // display name shown in UI, can have spaces
	Email       string
	Password    string
	Role        string // pm | dev | admin
	CreatedAt   time.Time
}

type Group struct {
	ID          int64
	Title       string
	Description string
	CreatedBy   int64
	CreatedAt   time.Time
	// Joined
	CreatorName  string
	FeatureCount int
}

type Feature struct {
	ID          int64
	GroupID     *int64
	Title       string
	Description string
	Priority    string // urgent | high | medium | low
	Status      string // pending | in_progress | done | rejected | archived
	CreatedBy   int64
	AssignedTo  *int64
	CreatedAt   time.Time
	UpdatedAt   time.Time
	// Joined
	CreatorName string
	CreatorRole string
	GroupTitle  string
	// Computed
	IsWatched         bool
	HasUnreadComments bool
}

type GroupMember struct {
	UserID      int64
	DisplayName string
	Role        string
	Type        string // member | watch
}

type GroupSubscription struct {
	GroupID    int64
	GroupTitle string
	Type       string // member | watch
}

func (f Feature) CreatedAtLocal() string {
	return f.CreatedAt.In(shanghaiLoc).Format("2006-01-02 15:04")
}

func (f Feature) CreatorRoleLabel() string {
	switch f.CreatorRole {
	case "pm":
		return "产品经理"
	case "dev":
		return "开发工程师"
	case "admin":
		return "管理员"
	}
	return f.CreatorRole
}

func (f Feature) PriorityLabel() string {
	switch f.Priority {
	case "urgent":
		return "紧急"
	case "high":
		return "高"
	case "medium":
		return "中"
	case "low":
		return "低"
	}
	return f.Priority
}

func (f Feature) StatusLabel() string {
	switch f.Status {
	case "draft":
		return "草稿"
	case "pending":
		return "待处理"
	case "in_progress":
		return "进行中"
	case "done":
		return "已完成"
	case "rejected":
		return "已驳回"
	case "archived":
		return "已归档"
	}
	return f.Status
}

func (f Feature) StatusBadgeClass() string {
	switch f.Status {
	case "draft":
		return "badge-draft"
	case "pending":
		return "badge-pending"
	case "in_progress":
		return "badge-progress"
	case "done":
		return "badge-done"
	case "rejected":
		return "badge-rejected"
	case "archived":
		return "badge-archived"
	}
	return ""
}

func (f Feature) PriorityDotClass() string {
	switch f.Priority {
	case "urgent":
		return "dot-urgent"
	case "high":
		return "dot-high"
	case "medium":
		return "dot-medium"
	case "low":
		return "dot-low"
	}
	return ""
}

type FeatureEvent struct {
	ID         int64
	FeatureID  int64
	OperatorID int64
	Action     string // created | status_changed
	OldValue   string
	NewValue   string
	CreatedAt  time.Time
	// Joined
	OperatorName string
	OperatorRole string
}

func statusLabel(s string) string {
	switch s {
	case "draft":
		return "草稿"
	case "pending":
		return "待处理"
	case "in_progress":
		return "进行中"
	case "done":
		return "已完成"
	case "rejected":
		return "已驳回"
	case "archived":
		return "已归档"
	}
	return s
}

func (e *FeatureEvent) ActionDesc() string {
	switch e.Action {
	case "created":
		return "提交了此功能"
	case "status_changed":
		return "将状态从「" + statusLabel(e.OldValue) + "」改为「" + statusLabel(e.NewValue) + "」"
	case "edited":
		return "修改了提案内容"
	case "resubmitted":
		return "修改内容并重新提交了提案"
	}
	return e.Action
}

func (e *FeatureEvent) CreatedAtLocal() string {
	return e.CreatedAt.In(shanghaiLoc).Format("2006-01-02 15:04")
}

func (e *FeatureEvent) OperatorRoleLabel() string {
	switch e.OperatorRole {
	case "pm":
		return "产品经理"
	case "dev":
		return "开发工程师"
	case "admin":
		return "管理员"
	}
	return e.OperatorRole
}

type Comment struct {
	ID        int64
	FeatureID int64
	UserID    int64
	Content   string
	CreatedAt time.Time
	Username  string
	UserRole  string
}

func (c Comment) UserRoleLabel() string {
	switch c.UserRole {
	case "pm":
		return "产品经理"
	case "dev":
		return "开发工程师"
	case "admin":
		return "管理员"
	}
	return c.UserRole
}

type Notification struct {
	ID           int64
	UserID       int64
	FeatureID    int64
	CommentID    int64
	FromUser     string
	FeatureTitle string
	Message      string
	IsRead       bool
	CreatedAt    time.Time
}

func (n Notification) CreatedAtLocal() string {
	return n.CreatedAt.In(shanghaiLoc).Format("01-02 15:04")
}

func (n Notification) PreviewText() string {
	if n.Message != "" {
		return n.Message
	}
	if n.FeatureTitle == "" {
		return "你收到了一条系统通知"
	}
	return "在「" + n.FeatureTitle + "」里提到了你"
}

func NewCommentNotificationText(featureTitle string) string {
	if featureTitle == "" {
		return "在你提交的功能下发表了评论"
	}
	return "在你提交的「" + featureTitle + "」下发表了评论"
}

func MentionNotificationText(featureTitle string) string {
	if featureTitle == "" {
		return "提到了你"
	}
	return "在「" + featureTitle + "」里提到了你"
}

func FeatureStatusNotificationText(featureTitle, status string, automatic bool) string {
	target := "你提交的功能"
	if featureTitle != "" {
		target += "「" + featureTitle + "」"
	}
	switch status {
	case "in_progress":
		return "已受理" + target
	case "rejected":
		return "驳回了" + target
	case "done":
		return "已完成" + target
	case "archived":
		if automatic {
			return "已自动归档" + target
		}
		return "已归档" + target
	default:
		return "更新了" + target + "的状态为「" + statusLabel(status) + "」"
	}
}

type DirectMessage struct {
	ID            int64
	SenderID      int64
	RecipientID   int64
	Content       string
	IsRead        bool
	CreatedAt     time.Time
	SenderName    string
	RecipientName string
}

func (m DirectMessage) CreatedAtLocal() string {
	return m.CreatedAt.In(shanghaiLoc).Format("01-02 15:04")
}

type MessageContact struct {
	Kind        string
	UserID      int64
	Title       string
	Secondary   string
	Preview     string
	UnreadCount int
	LastAt      time.Time
	Active      bool
	Empty       bool
}

func (c MessageContact) Key() string {
	if c.Kind == "system" {
		return "system"
	}
	return c.Kind
}

func (c MessageContact) LastAtLabel() string {
	if c.LastAt.IsZero() {
		return ""
	}
	return c.LastAt.In(shanghaiLoc).Format("01-02 15:04")
}

type MessagePreview struct {
	Count int
	Items []*MessageContact
}

type Stats struct {
	Total      int
	Pending    int
	InProgress int
	Done       int
}

type Flash struct {
	Type    string // success | error | info
	Message string
}

// ── IM (Instant Messaging) models ──────────────────────────────────────────

type IMChannel struct {
	ID          int64
	Name        string // internal: "general", "dm:3_7"
	DisplayName string // shown in UI
	Description string
	Type        string // 'public' | 'private' | 'direct'
	CreatedBy   int64
	CreatedAt   time.Time
	// Computed (joined from query)
	UnreadCount int
	LastMsg     string
	LastMsgAt   time.Time
	IsMember    bool
	MyRole      string
}

func (c *IMChannel) IsPublic() bool { return c.Type == "public" }
func (c *IMChannel) IsDirect() bool { return c.Type == "direct" }

func (c *IMChannel) LastMsgAtLabel() string {
	if c.LastMsgAt.IsZero() {
		return ""
	}
	t := c.LastMsgAt.In(shanghaiLoc)
	today := time.Now().In(shanghaiLoc)
	if t.Format("2006-01-02") == today.Format("2006-01-02") {
		return t.Format("15:04")
	}
	return t.Format("01-02")
}

type IMMessage struct {
	ID        int64
	ChannelID int64
	UserID    int64
	Content   string
	ReplyToID *int64
	EditedAt  *time.Time
	DeletedAt *time.Time
	CreatedAt time.Time
	// Joined
	UserName    string
	UserDisplay string
}

func (m *IMMessage) IsDeleted() bool { return m.DeletedAt != nil }
func (m *IMMessage) IsEdited() bool  { return m.EditedAt != nil }

func (m *IMMessage) TimeLabel() string {
	return m.CreatedAt.In(shanghaiLoc).Format("15:04")
}

func (m *IMMessage) DateLabel() string {
	t := m.CreatedAt.In(shanghaiLoc)
	today := time.Now().In(shanghaiLoc)
	if t.Format("2006-01-02") == today.Format("2006-01-02") {
		return "今天"
	}
	yesterday := today.AddDate(0, 0, -1)
	if t.Format("2006-01-02") == yesterday.Format("2006-01-02") {
		return "昨天"
	}
	return t.Format("01月02日")
}

type IMChannelMember struct {
	ChannelID     int64
	UserID        int64
	Role          string
	LastReadMsgID int64
	JoinedAt      time.Time
	// Joined
	DisplayName string
	Username    string
}

// ── Attachments ────────────────────────────────────────────────────────────

type Attachment struct {
	ID         int64
	OwnerKind  string // "feature" | "comment" | "" (orphan, not yet attached)
	OwnerID    int64
	UploaderID int64
	PathFull   string // filesystem-relative path, e.g. "2026/04/abc123-full.jpg"
	PathThumb  string
	Width      int
	Height     int
	Bytes      int64
	Original   string // original filename, for alt text / download
	CreatedAt  time.Time
}

// ThumbURL and FullURL map to routes served by handler.ServeUpload.
func (a *Attachment) ThumbURL() string { return fmt.Sprintf("/uploads/%d/thumb", a.ID) }
func (a *Attachment) FullURL() string  { return fmt.Sprintf("/uploads/%d/full", a.ID) }

// ── Notes（云笔记） ─────────────────────────────────────────────────────────

// Note 的 UpdatedAt 是毫秒精度的文本时间戳（strftime %Y-%m-%d %H:%M:%f），
// 同时充当乐观锁 token：保存时客户端回传打开时的值，不匹配返回 409。
// 笔记可见性三档：
//
//	public     所有登录用户可读写（默认）
//	restricted 仅创建者 + note_shares 名单内成员（按 role 分读/写）
//	private    仅创建者
const (
	NoteVisPublic     = "public"
	NoteVisRestricted = "restricted"
	NoteVisPrivate    = "private"
)

type Note struct {
	ID         int64
	Title      string
	ContentMD  string
	OwnerID    int64
	Visibility string // public | restricted | private
	GroupID    int64  // 所属文档组，0 = 未分组
	CreatedAt  time.Time
	UpdatedAt  string // 原始文本，用于乐观锁比较与排序
	// Joined
	OwnerName   string
	UpdaterName string // 最后更新人显示名
	GroupName   string // 所属文档组名（未分组为空）
	MyAccess    string // 按查询者算出的权限档位：owner | edit | read | none
	IsFav       bool   // 查询者是否收藏了本篇（note_favorites 按用户各记各的）
}

func (n *Note) CanRead() bool {
	return n.MyAccess == "owner" || n.MyAccess == "edit" || n.MyAccess == "read"
}
func (n *Note) CanEdit() bool { return n.MyAccess == "owner" || n.MyAccess == "edit" }

// VisibilityLabel 顶栏权限按钮的中文标签。
func (n *Note) VisibilityLabel() string {
	switch n.Visibility {
	case NoteVisRestricted:
		return "受限"
	case NoteVisPrivate:
		return "私有"
	}
	return "团队可见"
}

// NoteGroup 文档组：侧栏文件树的文件夹节点，纯组织结构，**不承载权限**——
// 笔记落在哪个可见性分区仍由自身 visibility 决定，组只是分区内的一层嵌套。
type NoteGroup struct {
	ID      int64
	OwnerID int64
	Name    string
}

// NoteShare 受限笔记的名单成员（reader 只读 / editor 读写）。
type NoteShare struct {
	NoteID int64
	UserID int64
	Role   string // editor | reader
	// Joined
	Username    string
	DisplayName string
}

// UpdatedAtLabel 把毫秒精度时间戳转为界面显示格式（东八区）。
func (n Note) UpdatedAtLabel() string {
	t, err := time.ParseInLocation("2006-01-02 15:04:05.000", n.UpdatedAt, time.UTC)
	if err != nil {
		return n.UpdatedAt
	}
	return t.In(shanghaiLoc).Format("2006-01-02 15:04")
}

type NoteRevision struct {
	ID        int64
	NoteID    int64
	ContentMD string
	SavedBy   int64
	SavedAt   time.Time
	// Joined
	SaverName string
}

func (r NoteRevision) SavedAtLabel() string {
	return r.SavedAt.In(shanghaiLoc).Format("2006-01-02 15:04:05")
}

type NoteAttachment struct {
	ID         int64
	NoteID     int64
	Filename   string // 原始文件名
	StoredPath string // 磁盘相对路径，如 "12/a1b2c3d4e5f6a7b8.png"
	Size       int64
	CreatedAt  time.Time
}

// PageData is the top-level template context.
type PageData struct {
	CurrentUser   *User
	ActiveNav     string
	BannerMessage string
	Flash         *Flash
	Data          any
}
