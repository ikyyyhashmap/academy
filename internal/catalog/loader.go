package catalog

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"gopkg.in/yaml.v3"
)

type ResourceLink struct {
	Title string `yaml:"title" json:"title"`
	URL   string `yaml:"url" json:"url"`
	Kind  string `yaml:"kind,omitempty" json:"kind,omitempty"`
}

type RoadmapNode struct {
	ID            string         `yaml:"id" json:"id"`
	Title         string         `yaml:"title" json:"title"`
	Phase         string         `yaml:"phase,omitempty" json:"phase,omitempty"`
	Summary       string         `yaml:"summary,omitempty" json:"summary,omitempty"`
	PrereqIDs     []string       `yaml:"prereq_ids" json:"prereq_ids"`
	UnitSlugs     []string       `yaml:"unit_slugs" json:"unit_slugs"`
	Resources     []ResourceLink `yaml:"resources" json:"resources"`
	BestPractices []string       `yaml:"best_practices,omitempty" json:"best_practices,omitempty"`
}

type RoadmapSpec struct {
	Slug        string        `yaml:"slug" json:"slug"`
	Title       string        `yaml:"title" json:"title"`
	Track       string        `yaml:"track" json:"track"`
	Description string        `yaml:"description" json:"description"`
	Nodes       []RoadmapNode `yaml:"nodes" json:"nodes"`
}

type CodeTestCase struct {
	Name           string `yaml:"name" json:"name"`
	Input          string `yaml:"input" json:"input"`
	ExpectedOutput string `yaml:"expected_output" json:"expectedOutput"`
	IsHidden       bool   `yaml:"is_hidden" json:"isHidden,omitempty"`
}

type UnitSpec struct {
	Slug          string   `yaml:"slug" json:"slug"`
	Title         string   `yaml:"title" json:"title"`
	Source        string   `yaml:"-" json:"source"`
	CourseName    string   `yaml:"-" json:"courseName"`
	Mode          string   `yaml:"mode" json:"mode"`
	Category      string   `yaml:"category" json:"category"`
	Difficulty    string   `yaml:"difficulty" json:"difficulty"`
	Image         string   `yaml:"image,omitempty" json:"image,omitempty"`
	Points        int      `yaml:"points" json:"points"`
	Tags          []string `yaml:"tags" json:"tags"`
	TopologyFile  string   `yaml:"topology" json:"topologyFile,omitempty"`
	GraderFile    string   `yaml:"grader" json:"graderFile,omitempty"`
	TimeLimitMs   int      `yaml:"time_limit_ms" json:"timeLimitMs,omitempty"`
	MemoryLimitMb int      `yaml:"memory_limit_mb" json:"memoryLimitMb,omitempty"`
	Markdown      string   `yaml:"-" json:"markdown"`
	TopologyYAML  string   `yaml:"-" json:"topologyYaml,omitempty"`
	// GraderScript holds the grade.sh contents. It is only ever sent to runnerd
	// (instructor-authored, from the content repo) and is stripped from the public unit API.
	GraderScript string            `yaml:"-" json:"graderScript,omitempty"`
	Templates    map[string]string `yaml:"-" json:"templates,omitempty"`
	Tests        []CodeTestCase    `yaml:"-" json:"tests,omitempty"`
	HiddenTests  int               `yaml:"-" json:"hiddenTestCount,omitempty"`
}

type ExamTask struct {
	UnitSlug string `yaml:"unit_slug" json:"unitSlug"`
	Points   int    `yaml:"points" json:"points"`
}

type ExamSpec struct {
	Slug            string     `yaml:"slug" json:"id"`
	Title           string     `yaml:"title" json:"title"`
	Description     string     `yaml:"description" json:"description"`
	DurationMinutes int        `yaml:"duration_minutes" json:"durationMinutes"`
	PinCommitSHA    bool       `yaml:"pin_commit_sha" json:"pinCommitSha"`
	Tasks           []ExamTask `yaml:"tasks" json:"tasks"`
	Instructions    string     `yaml:"-" json:"instructionsMarkdown"`
}

type BlogPostSpec struct {
	Slug           string   `yaml:"slug" json:"slug"`
	Title          string   `yaml:"title" json:"title"`
	Kind           string   `yaml:"kind" json:"kind"`
	Author         string   `yaml:"author" json:"author"`
	PublishedAt    string   `yaml:"published_at" json:"publishedAt"`
	ReadMinutes    int      `yaml:"read_minutes" json:"readMinutes"`
	Tags           []string `yaml:"tags" json:"tags"`
	LinkedUnitSlug string   `yaml:"linked_unit_slug" json:"linkedUnitSlug,omitempty"`
	Summary        string   `yaml:"summary" json:"summary"`
	Markdown       string   `yaml:"-" json:"markdown"`
}

type Bundle struct {
	Roadmaps  []RoadmapSpec
	Units     []UnitSpec
	Exams     []ExamSpec
	BlogPosts []BlogPostSpec
}

// LoadDirectory parses and validates roadmaps, courses, practice units, exams, and blog posts.
func LoadDirectory(root string) (*Bundle, error) {
	b := &Bundle{}

	if err := loadRoadmaps(filepath.Join(root, "roadmaps"), b); err != nil {
		return nil, err
	}
	if err := loadCourses(filepath.Join(root, "courses"), b); err != nil {
		return nil, err
	}
	if err := loadPractice(filepath.Join(root, "practice"), b); err != nil {
		return nil, err
	}
	if err := loadExams(filepath.Join(root, "exams"), b); err != nil {
		return nil, err
	}
	if err := loadBlog(filepath.Join(root, "blog"), b); err != nil {
		return nil, err
	}

	unitSet := make(map[string]struct{}, len(b.Units))
	for _, u := range b.Units {
		unitSet[u.Slug] = struct{}{}
	}
	for _, rm := range b.Roadmaps {
		if err := ValidateDAG(rm); err != nil {
			return nil, fmt.Errorf("roadmap %s: %w", rm.Slug, err)
		}
		for _, n := range rm.Nodes {
			for _, us := range n.UnitSlugs {
				if _, ok := unitSet[us]; !ok {
					return nil, fmt.Errorf("roadmap %s node %s references unknown unit %q", rm.Slug, n.ID, us)
				}
			}
		}
	}

	return b, nil
}

// ValidateDAG checks that a roadmap's prereq_ids form a valid acyclic graph using 3-color DFS.
func ValidateDAG(rm RoadmapSpec) error {
	if rm.Slug == "" || rm.Title == "" {
		return fmt.Errorf("roadmap slug and title are required")
	}
	nodes := make(map[string]RoadmapNode, len(rm.Nodes))
	for _, n := range rm.Nodes {
		if n.ID == "" {
			return fmt.Errorf("roadmap node missing id")
		}
		nodes[n.ID] = n
	}

	const (
		unvisited = 0
		visiting  = 1
		visited   = 2
	)
	state := make(map[string]int, len(nodes))

	var dfs func(id string) error
	dfs = func(id string) error {
		switch state[id] {
		case visiting:
			return fmt.Errorf("cycle detected involving node %q", id)
		case visited:
			return nil
		}
		n, ok := nodes[id]
		if !ok {
			return fmt.Errorf("unknown prerequisite node %q", id)
		}
		state[id] = visiting
		for _, pid := range n.PrereqIDs {
			if err := dfs(pid); err != nil {
				return err
			}
		}
		state[id] = visited
		return nil
	}

	for id := range nodes {
		if state[id] == unvisited {
			if err := dfs(id); err != nil {
				return err
			}
		}
	}
	return nil
}

func loadRoadmaps(dir string, b *Bundle) error {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || (!strings.HasSuffix(e.Name(), ".yaml") && !strings.HasSuffix(e.Name(), ".yml")) {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return err
		}
		var rm RoadmapSpec
		if err := yaml.Unmarshal(raw, &rm); err != nil {
			return fmt.Errorf("parse %s: %w", e.Name(), err)
		}
		b.Roadmaps = append(b.Roadmaps, rm)
	}
	return nil
}

func loadCourses(dir string, b *Bundle) error {
	courses, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, c := range courses {
		if !c.IsDir() {
			continue
		}
		unitsDir := filepath.Join(dir, c.Name())
		units, err := os.ReadDir(unitsDir)
		if err != nil {
			return err
		}
		for _, u := range units {
			if !u.IsDir() {
				continue
			}
			spec, err := loadUnitDir(filepath.Join(unitsDir, u.Name()), "course", c.Name(), "lesson.md")
			if err != nil {
				return err
			}
			b.Units = append(b.Units, spec)
		}
	}
	return nil
}

func loadPractice(dir string, b *Bundle) error {
	units, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, u := range units {
		if !u.IsDir() {
			continue
		}
		spec, err := loadUnitDir(filepath.Join(dir, u.Name()), "practice", "", "prompt.md")
		if err != nil {
			return err
		}
		b.Units = append(b.Units, spec)
	}
	return nil
}

func loadUnitDir(dir, source, courseName, mdName string) (UnitSpec, error) {
	raw, err := os.ReadFile(filepath.Join(dir, "unit.yaml"))
	if err != nil {
		return UnitSpec{}, fmt.Errorf("read unit.yaml in %s: %w", dir, err)
	}
	var spec UnitSpec
	if err := yaml.Unmarshal(raw, &spec); err != nil {
		return UnitSpec{}, fmt.Errorf("parse unit.yaml in %s: %w", dir, err)
	}
	if spec.Slug == "" || spec.Title == "" {
		return UnitSpec{}, fmt.Errorf("unit in %s missing slug or title", dir)
	}
	switch spec.Mode {
	case "code", "ctf", "network":
	default:
		return UnitSpec{}, fmt.Errorf("unit %s invalid mode %q", spec.Slug, spec.Mode)
	}
	switch spec.Difficulty {
	case "easy", "medium", "hard":
	default:
		return UnitSpec{}, fmt.Errorf("unit %s invalid difficulty %q", spec.Slug, spec.Difficulty)
	}
	spec.Source = source
	spec.CourseName = courseName

	if mdBytes, err := os.ReadFile(filepath.Join(dir, mdName)); err == nil {
		spec.Markdown = string(mdBytes)
	}
	if spec.TopologyFile != "" {
		topoBytes, err := os.ReadFile(filepath.Join(dir, spec.TopologyFile))
		if err != nil {
			return UnitSpec{}, fmt.Errorf("unit %s missing topology %s: %w", spec.Slug, spec.TopologyFile, err)
		}
		spec.TopologyYAML = string(topoBytes)
	}
	if spec.GraderFile != "" {
		graderBytes, err := os.ReadFile(filepath.Join(dir, spec.GraderFile))
		if err != nil {
			return UnitSpec{}, fmt.Errorf("unit %s missing grader %s: %w", spec.Slug, spec.GraderFile, err)
		}
		spec.GraderScript = string(graderBytes)
	}

	if tmplEntries, err := os.ReadDir(filepath.Join(dir, "template")); err == nil {
		extLang := map[string]string{".py": "python", ".cpp": "cpp", ".go": "go", ".sh": "bash"}
		templates := make(map[string]string)
		for _, te := range tmplEntries {
			if te.IsDir() {
				continue
			}
			if lang, ok := extLang[filepath.Ext(te.Name())]; ok {
				if raw, err := os.ReadFile(filepath.Join(dir, "template", te.Name())); err == nil {
					templates[lang] = string(raw)
				}
			}
		}
		if len(templates) > 0 {
			spec.Templates = templates
		}
	}

	if testEntries, err := os.ReadDir(filepath.Join(dir, "tests")); err == nil {
		for _, te := range testEntries {
			if te.IsDir() || !strings.HasSuffix(te.Name(), ".in") {
				continue
			}
			base := strings.TrimSuffix(te.Name(), ".in")
			inBytes, errIn := os.ReadFile(filepath.Join(dir, "tests", te.Name()))
			outBytes, errOut := os.ReadFile(filepath.Join(dir, "tests", base+".out"))
			if errIn == nil && errOut == nil {
				hidden := strings.HasPrefix(base, "hidden")
				spec.Tests = append(spec.Tests, CodeTestCase{
					Name:           base,
					Input:          string(inBytes),
					ExpectedOutput: string(outBytes),
					IsHidden:       hidden,
				})
				if hidden {
					spec.HiddenTests++
				}
			}
		}
	}

	return spec, nil
}

func loadExams(dir string, b *Bundle) error {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		examDir := filepath.Join(dir, e.Name())
		raw, err := os.ReadFile(filepath.Join(examDir, "exam.yaml"))
		if err != nil {
			return err
		}
		var ex ExamSpec
		if err := yaml.Unmarshal(raw, &ex); err != nil {
			return err
		}
		if ex.Slug == "" || ex.Title == "" {
			return fmt.Errorf("exam in %s missing slug or title", examDir)
		}
		if mdBytes, err := os.ReadFile(filepath.Join(examDir, "instructions.md")); err == nil {
			ex.Instructions = string(mdBytes)
		}
		b.Exams = append(b.Exams, ex)
	}
	return nil
}

func loadBlog(dir string, b *Bundle) error {
	entries, err := os.ReadDir(dir)
	if os.IsNotExist(err) {
		return nil
	}
	if err != nil {
		return err
	}
	for _, e := range entries {
		if e.IsDir() || !strings.HasSuffix(e.Name(), ".md") {
			continue
		}
		raw, err := os.ReadFile(filepath.Join(dir, e.Name()))
		if err != nil {
			return err
		}
		fm, body, err := splitFrontmatter(string(raw))
		if err != nil {
			return fmt.Errorf("blog %s: %w", e.Name(), err)
		}
		var post BlogPostSpec
		if err := yaml.Unmarshal([]byte(fm), &post); err != nil {
			return fmt.Errorf("blog %s frontmatter: %w", e.Name(), err)
		}
		switch post.Kind {
		case "article", "guide", "writeup":
		default:
			return fmt.Errorf("blog %s invalid kind %q (expected article|guide|writeup)", e.Name(), post.Kind)
		}
		post.Markdown = body
		b.BlogPosts = append(b.BlogPosts, post)
	}
	return nil
}

func splitFrontmatter(content string) (string, string, error) {
	if !strings.HasPrefix(content, "---\n") {
		return "", "", fmt.Errorf("missing YAML frontmatter")
	}
	rest := strings.TrimPrefix(content, "---\n")
	idx := strings.Index(rest, "\n---\n")
	if idx < 0 {
		return "", "", fmt.Errorf("unterminated YAML frontmatter")
	}
	return rest[:idx], strings.TrimSpace(rest[idx+5:]), nil
}
