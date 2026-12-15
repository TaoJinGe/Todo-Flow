package db_test

import (
	"path/filepath"
	"testing"

	"github.com/TaoJinGe/todo-flow/app/db"
)

// TestMigrationV5PurgesTags 标签功能移除后，v5 迁移必须清空标签关联与标签本体，
// 并把按标签分组的清单回落到按分组，避免看板出现空列。
func TestMigrationV5PurgesTags(t *testing.T) {
	path := filepath.Join(t.TempDir(), "purge.db")
	database, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	// 造数据：一个标签、一条关联、一个按标签分组的清单
	if _, err := database.SQL.Exec(`INSERT INTO tags(id, name, created_at, updated_at) VALUES('t1', 'download-ebook', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z')`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.SQL.Exec(`INSERT INTO lists(id, name, created_at, updated_at, group_by) VALUES('l1', 'x', '2026-01-01T00:00:00Z', '2026-01-01T00:00:00Z', 'tag')`); err != nil {
		t.Fatal(err)
	}
	if _, err := database.SQL.Exec(`INSERT INTO task_tags(task_id, tag_id) VALUES('missing-task', 't1')`); err != nil {
		t.Fatal(err)
	}
	// 回退迁移记录，模拟从 v0.2.62 升级
	if _, err := database.SQL.Exec(`DELETE FROM schema_migrations WHERE version = 5`); err != nil {
		t.Fatal(err)
	}
	database.Close()

	reopened, err := db.Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer reopened.Close()

	var tags, links int
	if err := reopened.SQL.QueryRow(`SELECT COUNT(*) FROM tags`).Scan(&tags); err != nil {
		t.Fatal(err)
	}
	if err := reopened.SQL.QueryRow(`SELECT COUNT(*) FROM task_tags`).Scan(&links); err != nil {
		t.Fatal(err)
	}
	if tags != 0 || links != 0 {
		t.Fatalf("tags=%d links=%d, want 0/0", tags, links)
	}
	var groupBy string
	if err := reopened.SQL.QueryRow(`SELECT group_by FROM lists WHERE id = 'l1'`).Scan(&groupBy); err != nil {
		t.Fatal(err)
	}
	if groupBy != "section" {
		t.Fatalf("group_by=%q, want section", groupBy)
	}
}
