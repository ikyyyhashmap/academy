package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	dbassets "academy/db"
	"academy/internal/auth"
	"academy/internal/catalog"
	"academy/internal/db"
	"academy/internal/server"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func main() {
	if len(os.Args) < 2 {
		log.Fatal("usage: server <serve|migrate|sync|seed|promote>")
	}

	switch os.Args[1] {
	case "serve":
		runServe()
	case "migrate":
		runMigrate(os.Args[2:])
	case "sync":
		runSync(os.Args[2:])
	case "seed":
		runSeed()
	case "promote":
		runPromote(os.Args[2:])
	default:
		log.Fatalf("unknown subcommand %q (expected serve|migrate|sync|seed|promote)", os.Args[1])
	}
}

func runServe() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	dsn := envOr("DATABASE_URL", "")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}

	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()

	if os.Getenv("AUTO_MIGRATE") == "true" {
		if err := applyMigrations(pool, "up"); err != nil {
			log.Fatalf("auto-migrate: %v", err)
		}
	}

	srv := server.New(db.New(pool), server.Config{
		FlagHMACSecret:       os.Getenv("FLAG_HMAC_SECRET"),
		ForgejoWebhookSecret: os.Getenv("FORGEJO_WEBHOOK_SECRET"),
		WebDistDir:           os.Getenv("WEB_DIST_DIR"),
		ContentDir:           os.Getenv("CONTENT_DIR"),
		ContentGitURL:        os.Getenv("CONTENT_GIT_URL"),
		RunnerAuthToken:      os.Getenv("RUNNER_AUTH_TOKEN"),
		RunnerURL:            os.Getenv("RUNNER_URL"),
		CookieSecure:         os.Getenv("COOKIE_SECURE") == "true",
	})

	addr := envOr("LISTEN_ADDR", ":8080")
	httpSrv := &http.Server{
		Addr:              addr,
		Handler:           srv.Handler(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		log.Printf("academy control plane listening on %s", addr)
		if err := httpSrv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("listen: %v", err)
		}
	}()

	<-ctx.Done()
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = httpSrv.Shutdown(shutdownCtx)
}

func runMigrate(args []string) {
	dir := "up"
	if len(args) > 0 {
		dir = args[0]
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()

	if err := applyMigrations(pool, dir); err != nil {
		log.Fatalf("migrate %s: %v", dir, err)
	}
	log.Printf("goose %s complete", dir)
}

func applyMigrations(pool *pgxpool.Pool, action string) error {
	goose.SetBaseFS(dbassets.MigrationsFS)
	if err := goose.SetDialect("postgres"); err != nil {
		return err
	}
	sqlDB := stdlib.OpenDBFromPool(pool)
	defer sqlDB.Close()

	switch action {
	case "up":
		return goose.Up(sqlDB, "migrations")
	case "down":
		return goose.Down(sqlDB, "migrations")
	case "status":
		return goose.Status(sqlDB, "migrations")
	default:
		return fmt.Errorf("unsupported migrate action %q", action)
	}
}

func runSync(args []string) {
	fs := flag.NewFlagSet("sync", flag.ExitOnError)
	dir := fs.String("dir", "./testdata/content", "path to local content repository")
	commit := fs.String("commit", "local-dev", "commit SHA label")
	dryRun := fs.Bool("dry-run", false, "validate YAML and DAG cycles without writing to PostgreSQL")
	_ = fs.Parse(args)

	bundle, err := catalog.LoadDirectory(*dir)
	if err != nil {
		log.Fatalf("content validation failed: %v", err)
	}
	log.Printf("validated %d roadmaps (0 DAG cycles), %d units, %d exams, %d blog posts",
		len(bundle.Roadmaps), len(bundle.Units), len(bundle.Exams), len(bundle.BlogPosts))

	if *dryRun {
		return
	}

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required unless --dry-run is set")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()

	if err := catalog.SyncBundle(context.Background(), db.New(pool), bundle, *commit, "cli"); err != nil {
		log.Fatalf("sync failed: %v", err)
	}
	log.Printf("synced commit %s to PostgreSQL", *commit)
}

func runSeed() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()

	ctx := context.Background()
	q := db.New(pool)
	pass := envOr("SEED_PASSWORD", "academy-dev-pass")
	hash, err := auth.HashPassword(pass)
	if err != nil {
		log.Fatalf("hash seed password: %v", err)
	}

	ensureUser := func(id, handle, email, name, role string) string {
		if existing, err := q.GetUserByHandleOrEmail(ctx, handle); err == nil {
			return existing.ID
		}
		u, err := q.CreateUser(ctx, db.CreateUserParams{
			ID:           id,
			Handle:       handle,
			Email:        email,
			DisplayName:  name,
			Role:         role,
			PasswordHash: hash,
		})
		if err != nil {
			log.Fatalf("seed user %s: %v", handle, err)
		}
		return u.ID
	}

	instID := ensureUser("usr-evance", "evance", "vance@academy.lan", "Prof. Elena Vance", "instructor")
	stuID := ensureUser("usr-mlin", "mlin", "mlin@academy.lan", "Maya Lin", "student")

	cls, err := q.GetClassroomByInviteCode(ctx, "NETSEC-410")
	if err != nil {
		cls, err = q.CreateClassroom(ctx, db.CreateClassroomParams{
			ID:           "cls-cs410",
			Name:         "CS-410: Network & Cyber Defense",
			Term:         "Fall 2026",
			InviteCode:   "NETSEC-410",
			InstructorID: instID,
		})
		if err != nil {
			log.Fatalf("seed classroom: %v", err)
		}
	}
	if err := q.AddClassroomMember(ctx, db.AddClassroomMemberParams{
		ClassroomID: cls.ID,
		UserID:      stuID,
	}); err != nil {
		log.Fatalf("seed classroom member: %v", err)
	}

	existingAsn, err := q.ListClassroomAssignments(ctx, cls.ID)
	if err == nil && len(existingAsn) == 0 {
		_, _ = q.CreateAssignment(ctx, db.CreateAssignmentParams{
			ID:          "asn-ospf",
			ClassroomID: cls.ID,
			Title:       "OSPF Area 0 Adjacency Repair",
			TargetType:  "unit",
			TargetSlug:  "ospf-area0-repair",
			DueDate:     "2026-12-10",
			MaxPoints:   100,
		})
		_, _ = q.CreateAssignment(ctx, db.CreateAssignmentParams{
			ID:          "asn-dijkstra",
			ClassroomID: cls.ID,
			Title:       "Shortest Path Link-State Cost",
			TargetType:  "unit",
			TargetSlug:  "dijkstra-routing-table",
			DueDate:     "2026-12-15",
			MaxPoints:   100,
		})
	}
	log.Printf("seeded instructor (evance), student (mlin), and classroom %s (%s)", cls.Name, cls.InviteCode)
}

func runPromote(args []string) {
	fs := flag.NewFlagSet("promote", flag.ExitOnError)
	user := fs.String("user", "", "handle or email")
	role := fs.String("role", "instructor", "student | instructor | admin")
	_ = fs.Parse(args)
	if *user == "" {
		log.Fatal("--user is required")
	}
	switch *role {
	case "student", "instructor", "admin":
	default:
		log.Fatalf("invalid role %q", *role)
	}
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL is required")
	}
	pool, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		log.Fatalf("connect postgres: %v", err)
	}
	defer pool.Close()
	q := db.New(pool)
	target, err := q.GetUserByHandleOrEmail(context.Background(), *user)
	if err != nil {
		log.Fatalf("user %q not found: %v", *user, err)
	}
	if err := q.UpdateUserRole(context.Background(), db.UpdateUserRoleParams{
		Handle: target.Handle,
		Role:   *role,
	}); err != nil {
		log.Fatalf("promote failed: %v", err)
	}
	log.Printf("updated %s role from %s to %s", target.Handle, target.Role, *role)
}

func envOr(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}
