package httpapi

import (
	"fmt"
	"html"
	"strings"
	"time"
	_ "time/tzdata" // the runtime image has no zoneinfo; expiry dates are shown in Paris time

	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/store"
)

// brandedMail is a transactional e-mail. The HTML is table based with inline
// styles (Outlook, Gmail, Apple Mail); Text is the plain-text alternative.
type brandedMail struct {
	Lang      string
	Preheader string
	Title     string
	Paras     []string
	Items     []string // optional bullet list
	ItemsHead string
	Button    string
	Link      string
	Note      string // small print under the button (expiry…)
	Footer    string
	Company   string
	Address   string
}

const (
	mailBrand = "#1d4ed8"
	mailInk   = "#0f172a"
	mailMuted = "#64748b"
)

func (m brandedMail) HTML() string {
	e := html.EscapeString
	var b strings.Builder
	fmt.Fprintf(&b, `<!DOCTYPE html><html lang="%s"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1"><meta name="color-scheme" content="light"><title>%s</title></head>`, e(m.Lang), e(m.Title))
	b.WriteString(`<body style="margin:0;padding:0;background-color:#eef2f7;-webkit-text-size-adjust:100%;">`)
	fmt.Fprintf(&b, `<div style="display:none;max-height:0;overflow:hidden;opacity:0;color:#eef2f7;">%s</div>`, e(m.Preheader))
	b.WriteString(`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" bgcolor="#eef2f7" style="background-color:#eef2f7;"><tr><td align="center" style="padding:32px 12px;">`)
	b.WriteString(`<table role="presentation" width="560" cellpadding="0" cellspacing="0" border="0" style="width:560px;max-width:100%;">`)
	// Header band.
	fmt.Fprintf(&b, `<tr><td bgcolor="%s" style="background-color:%s;border-radius:14px 14px 0 0;padding:22px 32px;">`, mailBrand, mailBrand)
	b.WriteString(`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tr>`)
	b.WriteString(`<td style="font-family:Arial,Helvetica,sans-serif;font-size:22px;line-height:26px;font-weight:bold;color:#ffffff;letter-spacing:-0.3px;">WebCard</td>`)
	fmt.Fprintf(&b, `<td align="right" style="font-family:Arial,Helvetica,sans-serif;font-size:12px;line-height:16px;color:#dbeafe;">%s</td>`, e(tr(m.Lang, "par ", "by ")+m.Company))
	b.WriteString(`</tr></table></td></tr>`)
	// Body.
	b.WriteString(`<tr><td bgcolor="#ffffff" style="background-color:#ffffff;padding:32px 32px 8px 32px;font-family:Arial,Helvetica,sans-serif;">`)
	fmt.Fprintf(&b, `<h1 style="margin:0 0 16px 0;font-size:22px;line-height:30px;color:%s;font-weight:bold;">%s</h1>`, mailInk, e(m.Title))
	for _, p := range m.Paras {
		fmt.Fprintf(&b, `<p style="margin:0 0 14px 0;font-size:15px;line-height:23px;color:#334155;">%s</p>`, e(p))
	}
	if len(m.Items) > 0 {
		b.WriteString(`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0" style="margin:4px 0 18px 0;background-color:#f8fafc;border:1px solid #e2e8f0;border-radius:10px;"><tr><td style="padding:14px 18px;font-family:Arial,Helvetica,sans-serif;">`)
		if m.ItemsHead != "" {
			fmt.Fprintf(&b, `<p style="margin:0 0 8px 0;font-size:13px;line-height:18px;color:%s;font-weight:bold;text-transform:uppercase;letter-spacing:0.4px;">%s</p>`, mailMuted, e(m.ItemsHead))
		}
		for _, it := range m.Items {
			fmt.Fprintf(&b, `<p style="margin:0 0 4px 0;font-size:15px;line-height:22px;color:%s;">&#8226;&nbsp;%s</p>`, mailInk, e(it))
		}
		b.WriteString(`</td></tr></table>`)
	}
	if m.Button != "" && m.Link != "" {
		// Bulletproof button: the table cell carries the colour for Outlook.
		fmt.Fprintf(&b, `<table role="presentation" cellpadding="0" cellspacing="0" border="0" style="margin:10px 0 18px 0;"><tr><td align="center" bgcolor="%s" style="background-color:%s;border-radius:10px;">`, mailBrand, mailBrand)
		fmt.Fprintf(&b, `<a href="%s" target="_blank" style="display:inline-block;padding:14px 28px;font-family:Arial,Helvetica,sans-serif;font-size:16px;line-height:20px;font-weight:bold;color:#ffffff;text-decoration:none;border-radius:10px;">%s</a>`, e(m.Link), e(m.Button))
		b.WriteString(`</td></tr></table>`)
	}
	if m.Note != "" {
		fmt.Fprintf(&b, `<p style="margin:0 0 18px 0;font-size:13px;line-height:20px;color:%s;">%s</p>`, mailMuted, e(m.Note))
	}
	if m.Link != "" {
		fmt.Fprintf(&b, `<p style="margin:0 0 24px 0;font-size:12px;line-height:18px;color:%s;">%s<br><a href="%s" style="color:%s;word-break:break-all;">%s</a></p>`,
			mailMuted, e(tr(m.Lang, "Le bouton ne fonctionne pas ? Copiez ce lien dans votre navigateur :", "Button not working? Paste this link into your browser:")), e(m.Link), mailBrand, e(m.Link))
	}
	b.WriteString(`</td></tr>`)
	// Footer.
	b.WriteString(`<tr><td bgcolor="#ffffff" style="background-color:#ffffff;border-radius:0 0 14px 14px;padding:0 32px 28px 32px;font-family:Arial,Helvetica,sans-serif;">`)
	b.WriteString(`<table role="presentation" width="100%" cellpadding="0" cellspacing="0" border="0"><tr><td style="border-top:1px solid #e2e8f0;padding-top:16px;">`)
	if m.Footer != "" {
		fmt.Fprintf(&b, `<p style="margin:0 0 8px 0;font-size:12px;line-height:18px;color:%s;">%s</p>`, mailMuted, e(m.Footer))
	}
	sig := tr(m.Lang, "WebCard, la carte de visite numérique de ", "WebCard, the digital business card by ") + m.Company
	if m.Address != "" {
		sig += " · " + m.Address
	}
	fmt.Fprintf(&b, `<p style="margin:0;font-size:12px;line-height:18px;color:#94a3b8;">%s</p>`, e(sig))
	b.WriteString(`</td></tr></table></td></tr></table></td></tr></table></body></html>`)
	return b.String()
}

func (m brandedMail) Text() string {
	var b strings.Builder
	b.WriteString(m.Title + "\n" + strings.Repeat("=", len([]rune(m.Title))) + "\n\n")
	for _, p := range m.Paras {
		b.WriteString(p + "\n\n")
	}
	if len(m.Items) > 0 {
		if m.ItemsHead != "" {
			b.WriteString(m.ItemsHead + "\n")
		}
		for _, it := range m.Items {
			b.WriteString("  - " + it + "\n")
		}
		b.WriteString("\n")
	}
	if m.Link != "" {
		b.WriteString(m.Button + " : " + m.Link + "\n\n")
	}
	if m.Note != "" {
		b.WriteString(m.Note + "\n\n")
	}
	if m.Footer != "" {
		b.WriteString(m.Footer + "\n\n")
	}
	b.WriteString("-- \nWebCard · " + m.Company)
	if m.Address != "" {
		b.WriteString(" · " + m.Address)
	}
	b.WriteString("\n")
	return b.String()
}

var monthsFR = []string{"janvier", "février", "mars", "avril", "mai", "juin", "juillet", "août", "septembre", "octobre", "novembre", "décembre"}

func longDate(lang string, t time.Time) string {
	t = t.In(parisTZ())
	if lang == "en" {
		return t.Format("January 2, 2006 at 15:04")
	}
	return fmt.Sprintf("%d %s %d à %s", t.Day(), monthsFR[t.Month()-1], t.Year(), t.Format("15h04"))
}

func parisTZ() *time.Location {
	if l, err := time.LoadLocation("Europe/Paris"); err == nil {
		return l
	}
	return time.UTC
}

func leadFieldLabel(lang, key string) string {
	switch key {
	case "name":
		return tr(lang, "Nom", "Name")
	case "email":
		return tr(lang, "E-mail", "Email")
	case "phone":
		return tr(lang, "Téléphone", "Phone")
	case "company":
		return tr(lang, "Société", "Company")
	case "job":
		return tr(lang, "Fonction", "Job title")
	case "message":
		return tr(lang, "Message", "Message")
	default:
		return key
	}
}

// leadNotificationMail builds the card-owner notification for a new lead.
func (s *Server) leadNotificationMail(lang, cardName string, payload map[string]interface{}, at time.Time) brandedMail {
	company := s.cfg.LegalCompany
	if company == "" {
		company = "Genevois Informatique"
	}
	var items []string
	for _, k := range []string{"name", "email", "phone", "company", "job", "message"} {
		if v, ok := payload[k].(string); ok && strings.TrimSpace(v) != "" {
			items = append(items, leadFieldLabel(lang, k)+": "+v)
		}
	}
	link := strings.TrimRight(s.cfg.PublicBaseURL, "/") + "/app/leads"
	return brandedMail{
		Lang:      lang,
		Company:   company,
		Address:   s.cfg.LegalAddress,
		Title:     tr(lang, "Nouveau contact", "New contact"),
		Preheader: tr(lang, "Une personne vous a laissé ses coordonnées depuis votre carte « "+cardName+" ».", "Someone shared their details from your card “"+cardName+"”."),
		Paras: []string{
			tr(lang, "Bonjour,", "Hello,"),
			tr(lang,
				"Vous avez reçu un nouveau contact via le formulaire de votre carte WebCard.",
				"You received a new contact through your WebCard form."),
			tr(lang, "Carte : "+cardName, "Card: "+cardName),
			tr(lang, "Reçu le "+longDate(lang, at), "Received on "+longDate(lang, at)),
		},
		ItemsHead: tr(lang, "Coordonnées", "Contact details"),
		Items:     items,
		Button:    tr(lang, "Voir mes contacts", "View my contacts"),
		Link:      link,
		Footer: tr(lang,
			"Vous recevez ce message car le formulaire de contact est activé sur votre carte. Vous pouvez désactiver ces notifications dans Mon compte.",
			"You receive this e-mail because the contact form is enabled on your card. You can turn off these notifications in your account settings."),
	}
}

func roleLabel(lang string, role models.OrgRole) string {
	switch role {
	case models.RoleOwner:
		return tr(lang, "propriétaire (gestion des membres, des cartes et de la charte)", "owner (manages members, cards and branding)")
	case models.RoleEditor:
		return tr(lang, "éditeur (création et modification de toutes les cartes)", "editor (creates and edits every card)")
	default:
		return tr(lang, "membre (gestion de vos propres cartes)", "member (manages your own cards)")
	}
}

// invitationMail builds the invitation e-mail in the invitee's language.
func (s *Server) invitationMail(lang, inviter, orgName string, role models.OrgRole, cards []store.InvitedCard, link string, expires time.Time) brandedMail {
	company := s.cfg.LegalCompany
	if company == "" {
		company = "Genevois Informatique"
	}
	who := inviter
	if who == "" {
		who = company
	}
	m := brandedMail{
		Lang:      lang,
		Company:   company,
		Address:   s.cfg.LegalAddress,
		Title:     tr(lang, "Vous êtes invité(e) sur WebCard", "You're invited to WebCard"),
		Preheader: tr(lang, who+" vous invite à rejoindre « "+orgName+" » sur WebCard.", who+" invited you to join “"+orgName+"” on WebCard."),
		Paras: []string{
			tr(lang, "Bonjour,", "Hello,"),
			tr(lang,
				fmt.Sprintf("%s vous invite à rejoindre l'espace « %s » sur WebCard, la carte de visite numérique offerte par %s à ses clients.", who, orgName, company),
				fmt.Sprintf("%s invited you to join the “%s” space on WebCard, the digital business card %s provides to its clients.", who, orgName, company)),
			tr(lang, "Votre rôle : ", "Your role: ") + roleLabel(lang, role) + ".",
			tr(lang, "Partagez votre carte d'un lien ou d'un QR code, ajoutez-la à votre Wallet, créez votre signature e-mail et vos fonds visio en quelques clics.",
				"Share your card with a link or a QR code, add it to your Wallet, and create your e-mail signature and video-call backgrounds in a few clicks."),
		},
		Button: tr(lang, "Accepter l'invitation", "Accept the invitation"),
		Link:   link,
		Note: tr(lang, "Cette invitation est valable jusqu'au "+longDate(lang, expires)+" (heure de Paris). Aucun mot de passe : vous vous connecterez ensuite par lien magique.",
			"This invitation is valid until "+longDate(lang, expires)+" (Paris time). No password needed: you will then sign in with a magic link."),
		Footer: tr(lang, "Si vous ne vous attendiez pas à cette invitation, ignorez simplement ce message : aucun compte ne sera créé.",
			"If you were not expecting this invitation, simply ignore this e-mail: no account will be created."),
	}
	if len(cards) > 0 {
		m.ItemsHead = tr(lang, "Cartes qui vous attendent", "Cards waiting for you")
		for _, c := range cards {
			m.Items = append(m.Items, c.Label)
		}
	}
	return m
}
