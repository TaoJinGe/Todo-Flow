package releasecheck

import (
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

type noteRequirement struct {
	file string
	must []string
}

// 每个语言文件都必须出现的语义要点（大小写不敏感，中文按原样）。
// 共享模板见 docs/releases/_shared/upgrade-migration-warning.md。
var noteRequirements = []noteRequirement{
	{"README.md", []string{
		"v0.2.63", "v0.2.62", "已完成旧标签清理迁移", "不新增数据迁移", "旧标签",
		"标签分组", "按分组", "立即备份", "校验", "设置 → 数据", ".db",
		"无法在应用内使用旧标签", "不承诺降级或恢复路径", "其他语言升级提醒",
	}},
	{"README.en.md", []string{
		"v0.2.63", "v0.2.62", "completed the legacy tag cleanup migration",
		"adds no new data migration", "legacy tags", "tag-based grouping", "section grouping",
		"Back up now", "Verify", "Settings → Data", ".db",
		"will not make tags usable again", "No downgrade or recovery path is promised",
	}},
	{"README.es.md", []string{
		"v0.2.63", "v0.2.62", "ha completado la migración de limpieza de etiquetas antiguas",
		"no añade nuevas migraciones de datos", "etiquetas antiguas", "agrupación por etiquetas",
		"agrupación por secciones", "Crear copia ahora", "Verificar", "Ajustes → Datos", ".db",
		"no recupera etiquetas utilizables", "ninguna ruta de degradación ni de recuperación",
	}},
	{"README.zh-TW.md", []string{
		"v0.2.63", "v0.2.62", "已完成舊標籤清理遷移", "不新增資料遷移", "舊標籤",
		"標籤分組", "按分組", "立即備份", "驗證", "設定 → 資料", ".db",
		"無法", "降級或還原路徑",
	}},
	{"README.ja.md", []string{
		"v0.2.63", "v0.2.62", "旧タグのクリーンアップ移行が完了", "新しいデータ移行を追加しません",
		"旧タグ", "タグによるグループ化", "セクションによるグループ化", "今すぐバックアップ",
		"検証", "設定 → データ", ".db", "タグは利用できません", "保証しません",
	}},
}

var (
	dataClaimPhrases = []string{
		"数据不受影响", "数据不会受影响", "不影响数据", "不會影響資料", "資料不受影響",
		"data is untouched", "data is unaffected", "data remains untouched", "does not affect your data",
		"doesn't affect your data", "without affecting your data", "los datos no se tocan",
		"los datos no se ven afectados", "no afecta a tus datos", "sin afectar tus datos",
		"データは保持されます", "データは影響を受けません", "データに影響しません",
	}
	dataQualifiers = []string{"任务", "任務", "标签", "標籤", "task", "tag", "tarea", "etiqueta", "タスク", "タグ"}
	broadClaimRE   = regexp.MustCompile(`(?i)(all\s+(earlier|previous|older)\s+versions|todas\s+las\s+versiones\s+anteriores|すべての(以前|旧|過去)のバージョン|所有.{0,8}(更早|舊|旧|之前|過去).{0,8}版本)`)
)

func findRepoRoot(t *testing.T) string {
	t.Helper()
	dir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	for {
		if _, err := os.Stat(filepath.Join(dir, "go.mod")); err == nil {
			return dir
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			t.Fatal("找不到仓库根目录（go.mod）")
		}
		dir = parent
	}
}

func latestReleaseDir(t *testing.T, root string) string {
	t.Helper()
	if tag := strings.TrimSpace(os.Getenv("RELEASE_TAG")); tag != "" {
		return filepath.Join(root, "docs", "releases", "v"+strings.TrimPrefix(tag, "v"))
	}
	entries, err := os.ReadDir(filepath.Join(root, "docs", "releases"))
	if err != nil {
		t.Fatal(err)
	}
	type version struct {
		name string
		v    [3]int
	}
	var versions []version
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		m := regexp.MustCompile(`^v(\d+)\.(\d+)\.(\d+)$`).FindStringSubmatch(e.Name())
		if m == nil {
			continue
		}
		var v [3]int
		for i := 0; i < 3; i++ {
			v[i], _ = strconv.Atoi(m[i+1])
		}
		versions = append(versions, version{e.Name(), v})
	}
	if len(versions) == 0 {
		t.Fatal("docs/releases 下没有 vX.Y.Z 目录")
	}
	sort.Slice(versions, func(i, j int) bool {
		for k := 0; k < 3; k++ {
			if versions[i].v[k] != versions[j].v[k] {
				return versions[i].v[k] > versions[j].v[k]
			}
		}
		return versions[i].name > versions[j].name
	})
	return filepath.Join(root, "docs", "releases", versions[0].name)
}

func readRelease(dir, name string) (string, error) {
	b, err := os.ReadFile(filepath.Join(dir, name))
	if err != nil {
		return "", err
	}
	return string(b), nil
}

func missingMarkers(text string, must []string) []string {
	var missing []string
	lower := strings.ToLower(text)
	for _, marker := range must {
		if !strings.Contains(lower, strings.ToLower(marker)) {
			missing = append(missing, marker)
		}
	}
	return missing
}

// forbiddenClaimLines 返回未加“任务/标签”限定、却声称数据不受影响的整行。
func forbiddenClaimLines(text string) []string {
	var bad []string
	for _, line := range strings.Split(text, "\n") {
		lower := strings.ToLower(line)
		hasClaim := false
		for _, phrase := range dataClaimPhrases {
			if strings.Contains(lower, strings.ToLower(phrase)) {
				hasClaim = true
				break
			}
		}
		if !hasClaim {
			continue
		}
		qualified := false
		for _, q := range dataQualifiers {
			if strings.Contains(lower, strings.ToLower(q)) {
				qualified = true
				break
			}
		}
		if !qualified || broadClaimRE.MatchString(line) {
			bad = append(bad, strings.TrimSpace(line))
		}
	}
	return bad
}

func checkReleaseDir(dir string) error {
	var problems []string
	for _, req := range noteRequirements {
		text, err := readRelease(dir, req.file)
		if err != nil {
			problems = append(problems, fmt.Sprintf("%s: %v", req.file, err))
			continue
		}
		if missing := missingMarkers(text, req.must); len(missing) > 0 {
			problems = append(problems, fmt.Sprintf("%s 缺少历史迁移警告要点: %s", req.file, strings.Join(missing, " / ")))
		}
		if bad := forbiddenClaimLines(text); len(bad) > 0 {
			problems = append(problems, fmt.Sprintf("%s 含未限定的数据不受影响声明: %s", req.file, strings.Join(bad, " | ")))
		}
	}
	// 简体中文 README 是 GitHub Release 正文，必须同时含另外四种语言的要点。
	if readme, err := readRelease(dir, "README.md"); err == nil {
		for _, req := range noteRequirements {
			if req.file == "README.md" {
				continue
			}
			if missing := missingMarkers(readme, req.must); len(missing) > 0 {
				problems = append(problems, fmt.Sprintf("README.md 缺少 %s 语言的升级提醒要点: %s", req.file, strings.Join(missing, " / ")))
			}
		}
	}
	if len(problems) > 0 {
		return fmt.Errorf("%s 发布说明未通过历史迁移警告校验：\n- %s", dir, strings.Join(problems, "\n- "))
	}
	return nil
}

func TestLatestReleaseNotesIncludeHistoricalMigrationWarning(t *testing.T) {
	root := findRepoRoot(t)
	dir := latestReleaseDir(t, root)
	if err := checkReleaseDir(dir); err != nil {
		t.Fatal(err)
	}
}

func TestBlanketUpgradeClaimsAreRejected(t *testing.T) {
	bad := []string{
		"- 从 v0.2.66 及更早版本升级：沿用原安装目录，数据不受影响。",
		"- 从 v0.2.67 及更早版本升级：数据不受影响。",
		"- From v0.2.67 or earlier: the existing install folder is reused; data is untouched.",
		"- Desde v0.2.67 o anterior: se reutiliza la carpeta existente; los datos no se tocan.",
		"- 從 v0.2.67 或更早版本：沿用原安裝目錄，資料不受影響。",
		"- v0.2.67 以前から：既存のインストール先を引き継ぎ、データは保持されます。",
		"- All earlier versions are safe: data is unaffected.",
		"- 所有更早版本升级均不影响数据。",
	}
	for _, line := range bad {
		if got := forbiddenClaimLines(line); len(got) == 0 {
			t.Errorf("应拦截但未拦截: %q", line)
		}
	}
	allowed := []string{
		"- 任务数据不受影响；标签数据在首次启动时被清理。",
		"- Task data is untouched; legacy tag data is purged on first launch.",
		"- Los datos de las tareas no se tocan; las etiquetas se borran.",
		"- タスクデータは保持されます。旧タグは削除されます。",
	}
	for _, line := range allowed {
		if got := forbiddenClaimLines(line); len(got) > 0 {
			t.Errorf("不应拦截带限定的说明: %q -> %v", line, got)
		}
	}
}
