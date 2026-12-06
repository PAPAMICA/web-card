package httpapi

import (
	"encoding/json"
	"net/http"
	"github.com/go-chi/chi/v5"

	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/vcard"
	"github.com/PAPAMICA/web-card/internal/wallet/apple"
	googlewallet "github.com/PAPAMICA/web-card/internal/wallet/google"
)

func (s *Server) handleWalletCapabilities(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]bool{
		"apple":  s.cfg.AppleWalletEnabled(),
		"google": s.cfg.GoogleWalletEnabled(),
	})
}

func (s *Server) handlePublicApplePass(w http.ResponseWriter, r *http.Request) {
	card, ok := s.resolvePublicCard(r)
	if !ok || !s.cfg.AppleWalletEnabled() {
		http.NotFound(w, r)
		return
	}
	pkpass, err := s.buildPKPass(card)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "génération pass échouée"})
		return
	}
	w.Header().Set("Content-Type", "application/vnd.apple.pkpass")
	w.Header().Set("Content-Disposition", `attachment; filename="webcard.pkpass"`)
	_, _ = w.Write(pkpass)
}

func (s *Server) handlePublicGoogleWallet(w http.ResponseWriter, r *http.Request) {
	card, ok := s.resolvePublicCard(r)
	if !ok || !s.cfg.GoogleWalletEnabled() {
		http.NotFound(w, r)
		return
	}
	url, err := s.buildGoogleSaveURL(card)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]string{"error": "lien Google Wallet échoué"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]string{"url": url})
}

func (s *Server) buildPKPass(card *models.ContactCard) ([]byte, error) {
	signer, err := apple.LoadSigner(s.cfg)
	if err != nil {
		return nil, err
	}
	var data models.CardData
	_ = json.Unmarshal(card.Data, &data)
	style := models.ParseWalletPassStyle(card.Wallet, card.Color1, card.Color2)
	logo, _ := loadLogoBytes(s, card)
	in := apple.BuildInput{
		Card:       card,
		CardData:   data,
		Style:      style,
		WebCardURL: s.cardPublicURL(card),
		LogoPNG:    logo,
	}
	return signer.BuildPKPass(in)
}

func (s *Server) buildGoogleSaveURL(card *models.ContactCard) (string, error) {
	var data models.CardData
	_ = json.Unmarshal(card.Data, &data)
	style := models.ParseWalletPassStyle(card.Wallet, card.Color1, card.Color2)
	logoURL := ""
	if card.AvatarPath != nil {
		logoURL = s.cfg.PublicBaseURL + ResolvePublicAssetURL(card, data.Avatar, "avatar")
	}
	return googlewallet.SaveURL(s.cfg, googlewallet.ObjectInput{
		IssuerID:   s.cfg.GoogleWalletIssuerID,
		Card:       card,
		CardData:   data,
		Style:      style,
		WebCardURL: s.cardPublicURL(card),
		LogoURL:    logoURL,
	})
}

func (s *Server) cardPublicURL(card *models.ContactCard) string {
	return s.cfg.PublicBaseURL + "/" + card.PublicID.String() + "/"
}

func loadLogoBytes(s *Server, card *models.ContactCard) ([]byte, error) {
	if card.AvatarPath == nil {
		return nil, nil
	}
	return vcard.LoadPhoto(*card.AvatarPath)
}

func (s *Server) patchWalletHandlers(api chi.Router) {
	api.Get("/wallet/capabilities", s.handleWalletCapabilities)
}