package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/PAPAMICA/web-card/internal/config"
	"github.com/PAPAMICA/web-card/internal/db"
	"github.com/PAPAMICA/web-card/internal/httpapi"
	"github.com/PAPAMICA/web-card/internal/importlegacy"
	"github.com/PAPAMICA/web-card/internal/store"
)

func main() {
	if len(os.Args) > 1 && os.Args[1] == "import-legacy" {
		runImportLegacy(os.Args[2:])
		return
	}
	runServer()
}

func runImportLegacy(args []string) {
	fs := flag.NewFlagSet("import-legacy", flag.ExitOnError)
	dir := fs.String("dir", ".", "dossier parent des UUID")
	uploadDir := fs.String("upload", "./uploads", "répertoire uploads")
	orgName := fs.String("org", "Importé", "nom organisation cible")
	_ = fs.Parse(args)
	if fs.NArg() > 0 {
		*dir = fs.Arg(0)
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	if *uploadDir != "" {
		cfg.UploadDir = *uploadDir
	}
	ctx := context.Background()
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	st := store.New(pool)
	rep, err := importlegacy.Run(ctx, st, importlegacy.Options{
		Dir: *dir, UploadDir: cfg.UploadDir, OrgName: *orgName,
	})
	if err != nil {
		log.Fatal(err)
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	_ = enc.Encode(rep)
	fmt.Printf("\nImport terminé : %d importées, %d ignorées, %d erreurs\n",
		len(rep.Imported), len(rep.Skipped), len(rep.Errors))
}

func runServer() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}
	_ = os.MkdirAll(cfg.UploadDir, 0o755)

	ctx := context.Background()
	pool, err := db.Connect(ctx, cfg.DatabaseURL)
	if err != nil {
		log.Fatal(err)
	}
	defer pool.Close()

	migDir := env("MIGRATIONS_DIR", "./migrations")
	files, err := db.LoadMigrationsFromDir(migDir)
	if err != nil {
		log.Fatal(err)
	}
	if err := db.Migrate(ctx, pool, files); err != nil {
		log.Fatal(err)
	}

	st := store.New(pool)
	if err := st.BootstrapSuperAdmin(ctx, cfg.AdminEmail); err != nil {
		log.Fatal(err)
	}

	var staticFS fs.FS
	dist := env("WEB_DIST", "./frontend/dist")
	if info, err := os.Stat(dist); err == nil && info.IsDir() {
		staticFS, _ = fs.Sub(os.DirFS(dist), ".")
	}

	srv := httpapi.New(cfg, st, staticFS)
	server := &http.Server{
		Addr:              cfg.HTTPAddr,
		Handler:           srv.Router(),
		ReadHeaderTimeout: 10 * time.Second,
	}

	go func() {
		tick := time.NewTicker(15 * time.Minute)
		defer tick.Stop()
		for range tick.C {
			_ = st.PurgeExpiredAuth(context.Background())
		}
	}()

	go func() {
		log.Printf("WebCard écoute sur %s", cfg.HTTPAddr)
		if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal(err)
		}
	}()

	ch := make(chan os.Signal, 1)
	signal.Notify(ch, syscall.SIGINT, syscall.SIGTERM)
	<-ch
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	_ = server.Shutdown(shutdownCtx)
}

func env(k, def string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return def
}
