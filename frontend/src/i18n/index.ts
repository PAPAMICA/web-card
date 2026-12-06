import i18n from 'i18next'
import { initReactI18next } from 'react-i18next'
import { fr } from './fr'
import { en } from './en'

export type Lang = 'fr' | 'en'

function readCookie(): Lang | null {
  const m = /(?:^|;\s*)webcard_lang=(fr|en)/.exec(document.cookie)
  return m ? (m[1] as Lang) : null
}

export function initialLang(): Lang {
  if (window.location.pathname === '/en' || window.location.pathname.startsWith('/en/')) return 'en'
  const c = readCookie()
  if (c) return c
  return navigator.language?.toLowerCase().startsWith('en') ? 'en' : 'fr'
}

export function setLang(lang: Lang) {
  document.cookie = `webcard_lang=${lang}; path=/; max-age=31536000; samesite=lax`
  document.documentElement.lang = lang
  void i18n.changeLanguage(lang)
}

void i18n.use(initReactI18next).init({
  resources: { fr: { translation: fr }, en: { translation: en } },
  lng: initialLang(),
  fallbackLng: 'fr',
  interpolation: { escapeValue: false },
  returnNull: false,
})

document.documentElement.lang = i18n.language

export default i18n
