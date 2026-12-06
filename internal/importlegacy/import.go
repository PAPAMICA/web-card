package importlegacy

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/google/uuid"

	"github.com/PAPAMICA/web-card/internal/carddata"
	"github.com/PAPAMICA/web-card/internal/legacyjson"
	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/publicid"
	"github.com/PAPAMICA/web-card/internal/store"
	"github.com/PAPAMICA/web-card/internal/upload"
)

type SkipEntry struct {
	ID     string `json:"id"`
	Reason string `json:"reason"`
}

type Report struct {
	Imported []string    `json:"imported"`
	Skipped  []SkipEntry `json:"skipped"`
	Errors   []string    `json:"errors"`
}

type Options struct {
	Dir       string
	UploadDir string
	OrgName   string
}

func Run(ctx context.Context, st *store.Store, opt Options) (Report, error) {
	var rep Report
	orgName := opt.OrgName
	if orgName == "" {
		orgName = "Importé"
	}
	org, err := st.GetOrganizationByName(ctx, orgName)
	if err != nil {
		if store.IsNoRows(err) {
			org, err = st.CreateOrganization(ctx, orgName)
			if err != nil {
				return rep, err
			}
		} else {
			return rep, err
		}
	}

	entries, err := os.ReadDir(opt.Dir)
	if err != nil {
		return rep, err
	}

	for _, e := range entries {
		if !e.IsDir() {
			continue
		}
		name := e.Name()
		pubID, ok, reason := resolveFolderPublicID(name)
		if !ok {
			rep.Skipped = append(rep.Skipped, SkipEntry{ID: name, Reason: reason})
			continue
		}
		dir := filepath.Join(opt.Dir, name)
		jsPath := filepath.Join(dir, "json_data.js")
		if _, err := os.Stat(jsPath); err != nil {
			rep.Skipped = append(rep.Skipped, SkipEntry{ID: name, Reason: "json_data.js absent"})
			continue
		}
		data, err := legacyjson.ParseRawFile(jsPath)
		if err != nil {
			rep.Errors = append(rep.Errors, fmt.Sprintf("%s: %v", name, err))
			continue
		}
		c1, _ := data["color1"].(string)
		c2, _ := data["color2"].(string)
		delete(data, "color1")
		delete(data, "color2")
		if !carddata.ValidHexColor(c1) {
			c1 = "#0288d1"
		}
		if !carddata.ValidHexColor(c2) {
			c2 = "#64b5f6"
		}

		cardDir := filepath.Join(opt.UploadDir, "cards", pubID)
		if err := os.MkdirAll(cardDir, 0o755); err != nil {
			rep.Errors = append(rep.Errors, fmt.Sprintf("%s: %v", name, err))
			continue
		}
		avatar, _ := data["avatar"].(string)
		welcome, _ := data["welcome_screen"].(string)
		avatarPath := copyIfExists(dir, relPath(avatar), cardDir, "avatar")
		welcomePath := copyIfExists(dir, relPath(welcome), cardDir, "welcome")
		vcardPath := copyIfExists(dir, "vcard.vcf", cardDir, "original")
		vcardPristine := vcardPath != nil

		if avatarPath != nil {
			data["avatar"] = upload.PublicURL(pubID, filepath.Base(*avatarPath))
		}
		if welcomePath != nil {
			data["welcome_screen"] = upload.PublicURL(pubID, filepath.Base(*welcomePath))
		}
		raw, err := json.Marshal(data)
		if err != nil {
			rep.Errors = append(rep.Errors, fmt.Sprintf("%s: %v", name, err))
			continue
		}

		_, err = st.UpsertCardByPublicID(ctx, org.ID, pubID, models.ThemeLegacy, c1, c2, raw, avatarPath, welcomePath, vcardPath, vcardPristine)
		if err != nil {
			rep.Errors = append(rep.Errors, fmt.Sprintf("%s: %v", name, err))
			continue
		}
		rep.Imported = append(rep.Imported, pubID)
	}
	return rep, nil
}

func resolveFolderPublicID(name string) (id string, ok bool, reason string) {
	if name == "template" {
		return "template", true, ""
	}
	if publicid.Valid(name) {
		return name, true, ""
	}
	if _, err := uuid.Parse(name); err == nil {
		return name, true, ""
	}
	return "", false, "identifiant public non reconnu (UUID ou legacy 37 car. avec k)"
}

func relPath(p string) string {
	p = strings.TrimPrefix(strings.TrimSpace(p), "./")
	if i := strings.IndexAny(p, "?#"); i >= 0 {
		p = p[:i]
	}
	return p
}

// copyIfExists copies rel (relative to dir, which it must not escape) into destDir.
func copyIfExists(dir, rel, destDir, base string) *string {
	if rel == "" || strings.Contains(rel, "://") {
		return nil
	}
	src := filepath.Join(dir, filepath.Clean("/"+rel))
	if fi, err := os.Stat(src); err != nil || !fi.Mode().IsRegular() {
		return nil
	}
	ext := filepath.Ext(src)
	dest := filepath.Join(destDir, base+ext)
	if err := copyFile(src, dest); err != nil {
		return nil
	}
	return &dest
}

func copyFile(src, dest string) error {
	in, err := os.Open(src)
	if err != nil {
		return err
	}
	defer in.Close()
	out, err := os.Create(dest)
	if err != nil {
		return err
	}
	defer out.Close()
	_, err = io.Copy(out, in)
	return err
}
