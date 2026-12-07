package httpapi

import (
	"strconv"
	"strings"

	"github.com/PAPAMICA/web-card/internal/carddata"
	"github.com/PAPAMICA/web-card/internal/models"
	"github.com/PAPAMICA/web-card/internal/signature"
)

func (s *Server) signatureAssets(c *models.ContactCard, d carddata.Data, brand *models.OrgBrand) signature.Assets {
	a := s.assetsOf(c, brand)
	v := c.UpdatedAt.Unix()
	pid := c.PublicPathID()
	pub := strings.TrimRight(s.cfg.PublicBaseURL, "/")
	abs := func(u string) string { return signature.AbsoluteHTTPS(pub, u) }

	img := func(stableKind, diskPath string) signature.Image {
		p := signature.PublicAssetPath(pid, stableKind, v)
		if p == "" || diskPath == "" {
			return signature.Image{}
		}
		w, h := imageSize(diskPath)
		return signature.Image{URL: abs(p), W: w, H: h}
	}

	photo := signature.Image{}
	if c.AvatarPath != nil && *c.AvatarPath != "" {
		photo = img("avatar", *c.AvatarPath)
	}
	logo := signature.Image{}
	logoDark := signature.Image{}
	lightFile, darkFile := s.logoFiles(c, brand)
	if usesBrandLogo(c, brand) {
		if u := abs(brand.LogoURL); u != "" {
			logo = signature.Image{URL: u, W: 0, H: 0}
			logo.W, logo.H = imageSize(lightFile)
		}
		if u := abs(brand.LogoDarkURL); u != "" {
			logoDark = signature.Image{URL: u, W: 0, H: 0}
			logoDark.W, logoDark.H = imageSize(darkFile)
		}
	} else {
		if a.Logo != "" {
			logo = img("logo", lightFile)
		}
		if a.LogoDark != "" {
			logoDark = img("logo-dark", darkFile)
		}
	}
	banner := signature.Image{}
	if c.BannerPath != nil && *c.BannerPath != "" {
		banner = img("banner", *c.BannerPath)
	}
	sigPhoto := signature.Image{}
	if c.SigPhotoPath != nil && *c.SigPhotoPath != "" {
		sigPhoto = img("sig-photo", *c.SigPhotoPath)
	}
	sigLogo := signature.Image{}
	if c.SigLogoPath != nil && *c.SigLogoPath != "" {
		sigLogo = img("sig-logo", *c.SigLogoPath)
	}

	out := signature.Assets{
		CardURL:  s.cardPublicURL(c) + "?src=email",
		Photo:    photo,
		SigPhoto: sigPhoto,
		Logo:     logo,
		LogoDark: logoDark,
		SigLogo:  sigLogo,
		Banner:   banner,
		QRURL:    abs("/" + pid + "/qr.png?size=240&v=" + strconv.FormatInt(v, 10)),
		VCardURL: abs("/" + pid + "/vcard.vcf"),
		IconBase: pub,
	}
	if s.cfg.AppleWalletEnabled() {
		out.AppleURL = abs("/" + pid + "/wallet.pkpass")
	}
	if s.cfg.GoogleWalletEnabled() {
		out.GoogleURL = abs("/" + pid + "/wallet/google")
	}
	return out
}
