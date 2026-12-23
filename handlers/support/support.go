package support

import (
	"encoding/csv"
	"io"
	"strconv"
	"strings"

	"app/actions"
	"app/models"
	"go.laravel.com/auth"
	"go.laravel.com/date"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"
)

type TicketForm struct {
	Subject string `json:"subject"`
	Body    string `json:"body"`
}

func (f *TicketForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Subject, rule.Required, rule.Min(5), rule.Max(160)),
		rule.Field(&f.Body, rule.Required, rule.Min(10), rule.Max(5000)),
	)
}

type MessageForm struct {
	Body       string `json:"body"`
	IsInternal bool   `json:"is_internal"`
}

func (f *MessageForm) Rules() validation.Rules {
	return validation.For(f, rule.Field(&f.Body, rule.Required, rule.Min(2), rule.Max(5000)))
}

type TicketUpdate struct {
	Status     string `json:"status"`
	Priority   string `json:"priority"`
	AssignedTo int64  `json:"assigned_to"`
}

func (f *TicketUpdate) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Status, rule.Required, rule.In("open", "pending", "resolved", "closed")),
		rule.Field(&f.Priority, rule.Required, rule.In("low", "normal", "high")),
		rule.Field(&f.AssignedTo, rule.Min(0)),
	)
}

type AnnouncementForm struct {
	Title    string `json:"title"`
	Body     string `json:"body"`
	Severity string `json:"severity"`
}

func (f *AnnouncementForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Title, rule.Required, rule.Min(5), rule.Max(160)),
		rule.Field(&f.Body, rule.Required, rule.Min(10), rule.Max(5000)),
		rule.Field(&f.Severity, rule.Required, rule.In("info", "maintenance", "incident")),
	)
}

type AuditFilters struct {
	Q            string `json:"q"`
	Action       string `json:"action"`
	ResourceType string `json:"resource_type"`
}

func CustomerIndex(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.RoleCustomer {
		return web.Abort(404)
	}
	customer, err := model.Query[models.Customer]().WhereEq("user_id", user.ID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	tickets, err := model.Query[models.SupportTicket]().WhereEq("customer_id", customer.ID).OrderByDesc("id").Paginate(r, r.Page(15))
	if err != nil {
		return web.Fail(err)
	}
	for i := range tickets.Items() {
		messages, err := model.Query[models.SupportMessage]().WhereEq("ticket_id", tickets.Items()[i].ID).WhereEq("is_internal", false).OrderBy("id").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		tickets.Items()[i].Messages = messages
	}
	return inertia.Render("Support/Customer", inertia.Props{"tickets": tickets.WithQueryString(), "user": user})
}

func CustomerStore(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.RoleCustomer {
		return web.Abort(404)
	}
	form, err := r.Validate[TicketForm]()
	if err != nil {
		return web.Fail(err)
	}
	customer, err := model.Query[models.Customer]().WhereEq("user_id", user.ID).First(r)
	if err != nil {
		return web.Fail(err)
	}
	ticket := models.SupportTicket{CustomerID: customer.ID, Subject: strings.TrimSpace(form.Subject), Status: "open", Priority: "normal"}
	if err := model.Create(r, &ticket); err != nil {
		return web.Fail(err)
	}
	message := models.SupportMessage{TicketID: ticket.ID, AuthorUserID: user.ID, Body: strings.TrimSpace(form.Body), CreatedAt: date.Now(r)}
	if err := model.Create(r, &message); err != nil {
		return web.Fail(err)
	}
	if err := recordAudit(r, user.ID, "ticket.created", "support_ticket", ticket.ID, "", ticket.Subject); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("support.index")
}

func CustomerReply(r *web.Request) *web.Response {
	user := models.CurrentUser(r)
	if user.Role != models.RoleCustomer {
		return web.Abort(404)
	}
	ticket, err := model.FromRoute[models.SupportTicket](r)
	if err != nil {
		return web.Fail(err)
	}
	customer, err := model.Query[models.Customer]().WhereEq("user_id", user.ID).First(r)
	if err != nil || ticket.CustomerID != customer.ID {
		return web.Abort(404)
	}
	if ticket.Status == "closed" {
		return web.Invalid("ticket", "This ticket is closed. Open a new ticket for further help.")
	}
	form, err := r.Validate[MessageForm]()
	if err != nil {
		return web.Fail(err)
	}
	message := models.SupportMessage{TicketID: ticket.ID, AuthorUserID: user.ID, Body: strings.TrimSpace(form.Body), CreatedAt: date.Now(r)}
	if err := model.Create(r, &message); err != nil {
		return web.Fail(err)
	}
	if err := recordAudit(r, user.ID, "ticket.message_added", "support_ticket", ticket.ID, "", "customer reply"); err != nil {
		return web.Fail(err)
	}
	ticket.Status = "open"
	ticket.UpdatedAt = date.Now(r)
	if err := model.Save(r, &ticket); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("support.index")
}

func AdminIndex(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSupport()); err != nil {
		return web.Fail(err)
	}
	filters, err := r.Query[struct {
		Status string `json:"status"`
	}]()
	if err != nil {
		return web.Fail(err)
	}
	query := model.Query[models.SupportTicket]().With("customer").OrderByDesc("updated_at").OrderByDesc("id")
	if filters.Status == "open" || filters.Status == "pending" || filters.Status == "resolved" || filters.Status == "closed" {
		query = query.WhereEq("status", filters.Status)
	}
	tickets, err := query.Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	for i := range tickets.Items() {
		messages, err := model.Query[models.SupportMessage]().WhereEq("ticket_id", tickets.Items()[i].ID).OrderBy("id").Get(r)
		if err != nil {
			return web.Fail(err)
		}
		tickets.Items()[i].Messages = messages
	}
	assignees, err := model.Query[models.User]().WhereEq("role", models.RoleSupportAgent).OrderBy("name").Get(r)
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Support/Admin", inertia.Props{"tickets": tickets.WithQueryString(), "assignees": assignees, "filters": filters, "user": models.CurrentUser(r)})
}

func AdminUpdate(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSupport()); err != nil {
		return web.Fail(err)
	}
	ticket, err := model.FromRoute[models.SupportTicket](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[TicketUpdate]()
	if err != nil {
		return web.Fail(err)
	}
	if form.AssignedTo > 0 {
		assignee, err := model.Find[models.User](r, form.AssignedTo)
		if err != nil || assignee.Role != models.RoleSupportAgent {
			return web.Invalid("assigned_to", "Choose an existing support agent.")
		}
		ticket.AssignedTo = &form.AssignedTo
	} else {
		ticket.AssignedTo = nil
	}
	ticket.Status, ticket.Priority, ticket.UpdatedAt = form.Status, form.Priority, date.Now(r)
	if err := model.Save(r, &ticket); err != nil {
		return web.Fail(err)
	}
	assignment := "unassigned"
	if ticket.AssignedTo != nil {
		assignment = strconv.FormatInt(*ticket.AssignedTo, 10)
	}
	if err := recordAudit(r, models.CurrentUser(r).ID, "ticket.updated", "support_ticket", ticket.ID, "", "status="+ticket.Status+"; priority="+ticket.Priority+"; assigned_to="+assignment); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("admin.support.index")
}

func AdminReply(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSupport()); err != nil {
		return web.Fail(err)
	}
	ticket, err := model.FromRoute[models.SupportTicket](r)
	if err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[MessageForm]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r)
	message := models.SupportMessage{TicketID: ticket.ID, AuthorUserID: user.ID, Body: strings.TrimSpace(form.Body), IsInternal: form.IsInternal, CreatedAt: date.Now(r)}
	if err := model.Create(r, &message); err != nil {
		return web.Fail(err)
	}
	ticket.UpdatedAt = date.Now(r)
	if err := model.Save(r, &ticket); err != nil {
		return web.Fail(err)
	}
	if err := recordAudit(r, user.ID, "ticket.message_added", "support_ticket", ticket.ID, "", "internal="+strconv.FormatBool(form.IsInternal)); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("admin.support.index")
}

func Announcements(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSupport()); err != nil {
		return web.Fail(err)
	}
	rows, err := model.Query[models.Announcement]().OrderByDesc("id").Paginate(r, r.Page(20))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Support/Announcements", inertia.Props{"announcements": rows.WithQueryString(), "user": models.CurrentUser(r)})
}

func AnnouncementStore(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSupport()); err != nil {
		return web.Fail(err)
	}
	form, err := r.Validate[AnnouncementForm]()
	if err != nil {
		return web.Fail(err)
	}
	announcement := models.Announcement{Title: strings.TrimSpace(form.Title), Body: strings.TrimSpace(form.Body), Severity: form.Severity, Status: "draft"}
	if err := model.Create(r, &announcement); err != nil {
		return web.Fail(err)
	}
	if err := recordAudit(r, models.CurrentUser(r).ID, "announcement.created", "announcement", announcement.ID, "", announcement.Title); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("admin.announcements.index")
}

func AnnouncementPublish(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageSupport()); err != nil {
		return web.Fail(err)
	}
	announcement, err := model.FromRoute[models.Announcement](r)
	if err != nil {
		return web.Fail(err)
	}
	if announcement.Status == "published" {
		announcement.Status = "draft"
		announcement.StartsAt = nil
	} else {
		now := date.Now(r)
		announcement.Status = "published"
		announcement.StartsAt = &now
		announcement.PublishedBy = &models.CurrentUser(r).ID
	}
	announcement.UpdatedAt = date.Now(r)
	if err := model.Save(r, &announcement); err != nil {
		return web.Fail(err)
	}
	if err := recordAudit(r, models.CurrentUser(r).ID, "announcement.status_changed", "announcement", announcement.ID, "", announcement.Status); err != nil {
		return web.Fail(err)
	}
	return web.RedirectRoute("admin.announcements.index")
}

func AuditIndex(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ViewAuditLogs()); err != nil {
		return web.Fail(err)
	}
	filters, err := r.Query[AuditFilters]()
	if err != nil {
		return web.Fail(err)
	}
	query := auditQuery(filters).OrderByDesc("id")
	rows, err := query.Paginate(r, r.Page(30))
	if err != nil {
		return web.Fail(err)
	}
	return inertia.Render("Support/Audit", inertia.Props{"logs": rows.WithQueryString(), "filters": filters, "user": models.CurrentUser(r)})
}

func AuditExport(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ViewAuditLogs()); err != nil {
		return web.Fail(err)
	}
	filters, err := r.Query[AuditFilters]()
	if err != nil {
		return web.Fail(err)
	}
	logs := auditQuery(filters).OrderBy("id").LazyByID(r, 500)
	return web.StreamDownload("veilnet-audit-log.csv", func(w io.Writer) error {
		rows := csv.NewWriter(w)
		if err := rows.Write([]string{"id", "actor_user_id", "action", "resource_type", "resource_id", "reason", "details", "created_at"}); err != nil {
			return err
		}
		for entry, err := range logs {
			if err != nil {
				return err
			}
			actor := ""
			if entry.ActorUserID != nil {
				actor = strconv.FormatInt(*entry.ActorUserID, 10)
			}
			if err := rows.Write([]string{strconv.FormatInt(entry.ID, 10), actor, entry.Action, entry.ResourceType, strconv.FormatInt(entry.ResourceID, 10), entry.Reason, entry.Details, entry.CreatedAt.Format("2006-01-02T15:04:05Z07:00")}); err != nil {
				return err
			}
		}
		rows.Flush()
		return rows.Error()
	})
}

func auditQuery(filters AuditFilters) *model.Builder[models.AuditLog] {
	query := model.Query[models.AuditLog]()
	if filters.Action != "" {
		query = query.WhereLike("action", "%"+strings.TrimSpace(filters.Action)+"%", false)
	}
	if filters.ResourceType != "" {
		query = query.WhereEq("resource_type", strings.TrimSpace(filters.ResourceType))
	}
	if filters.Q != "" {
		q := strings.TrimSpace(filters.Q)
		query = query.WhereRaw("(reason LIKE ? OR details LIKE ? OR resource_id = ?)", "%"+q+"%", "%"+q+"%", auditID(q))
	}
	return query
}

func recordAudit(r *web.Request, actorID int64, action, resource string, resourceID int64, reason, details string) error {
	return actions.RecordAudit(r, &actorID, action, resource, resourceID, reason, details)
}

func auditID(value string) int64 {
	id, _ := strconv.ParseInt(value, 10, 64)
	return id
}
