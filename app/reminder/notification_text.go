package reminder

import (
	"strconv"
	"strings"

	"github.com/TaoJinGe/todo-flow/app/platform"
)

// notificationTaskLimit 是多任务提醒正文中最多列出的任务条数。
const notificationTaskLimit = 3

// taskListNotification 生成逾期任务 / 今日待办提醒的标题与正文。
// 正文逐行列出最多 3 条任务标题，超过时追加“另有 N 条”；hideContent 时只保留分类标题与通用正文。
func taskListNotification(lang, titleKey string, titles []string, total int, hideContent bool) (string, string) {
	title := platform.Tr(lang, titleKey)
	if hideContent {
		return title, platform.Tr(lang, "notifyTitle")
	}
	body := strings.Join(titles, "\n")
	if more := total - len(titles); more > 0 {
		moreText := strings.ReplaceAll(platform.Tr(lang, "moreTasks"), "{n}", strconv.Itoa(more))
		body += "\n" + moreText
	}
	if body == "" {
		body = title
	}
	return title, body
}

// dueTaskTitles 读取指定到期条件（"<" 或 "<=" 今天）下的任务总数与最多 3 条标题。
func (s *Scheduler) dueTaskTitles(op, today string, wantTitles bool) ([]string, int) {
	total := 0
	base := `FROM tasks WHERE deleted_at='' AND parent_id='' AND status='todo' AND due_date <> '' AND due_date ` + op + ` ?`
	if err := s.db.SQL.QueryRow(`SELECT COUNT(*) `+base, today).Scan(&total); err != nil {
		return nil, 0
	}
	if total == 0 || !wantTitles {
		return nil, total
	}
	rows, err := s.db.SQL.Query(`SELECT title `+base+` ORDER BY due_date ASC, created_at ASC LIMIT ?`, today, notificationTaskLimit)
	if err != nil {
		return nil, total
	}
	defer rows.Close()
	titles := make([]string, 0, notificationTaskLimit)
	for rows.Next() {
		var title string
		if err := rows.Scan(&title); err != nil {
			continue
		}
		if title = strings.Join(strings.Fields(title), " "); title != "" {
			titles = append(titles, title)
		}
	}
	return titles, total
}
