import type { PublicCard } from '../lib/types'

const base: Omit<PublicCard, 'theme' | 'color1' | 'color2' | 'font_family' | 'data'> = {
  public_id: 'demo',
  url: '#',
  color_mode: 'light',
  profile: 'professional',
  assets: { avatar: '', welcome: '', logo: '', banner: '' },
  wallet: {},
  links: { vcard: '#', qr: '#' },
}

const people = {
  fr: [
    { firstname: 'Camille', lastname: 'Rochat', job: 'Directrice commerciale', company: 'Alpes Conseil SA', bio: 'Accompagner les PME romandes dans leur transformation numérique.' },
    { firstname: 'Luca', lastname: 'Bernasconi', job: 'Architecte', company: 'Atelier Lémanique', bio: 'Des bâtiments sobres, lumineux et durables.' },
    { firstname: 'Sofia', lastname: 'Meier', job: 'Fondatrice', company: 'Studio Meier', bio: 'Identité visuelle et design éditorial.' },
    { firstname: 'Antoine', lastname: 'Favre', job: 'Avocat associé', company: 'Favre & Partenaires', bio: 'Droit des affaires et des contrats.' },
    { firstname: 'Nora', lastname: 'Haddad', job: 'Responsable IT', company: 'Clinique du Parc', bio: 'Infrastructure, sécurité et support utilisateurs.' },
    { firstname: 'Jean', lastname: 'Dupont', job: 'Gérant', company: 'Dupont Sàrl', bio: 'Votre partenaire depuis 1998.' },
  ],
  en: [
    { firstname: 'Camille', lastname: 'Rochat', job: 'Sales director', company: 'Alpes Conseil SA', bio: 'Helping Swiss SMEs through their digital transformation.' },
    { firstname: 'Luca', lastname: 'Bernasconi', job: 'Architect', company: 'Atelier Lémanique', bio: 'Simple, bright and sustainable buildings.' },
    { firstname: 'Sofia', lastname: 'Meier', job: 'Founder', company: 'Studio Meier', bio: 'Visual identity and editorial design.' },
    { firstname: 'Antoine', lastname: 'Favre', job: 'Partner, attorney at law', company: 'Favre & Partners', bio: 'Business and contract law.' },
    { firstname: 'Nora', lastname: 'Haddad', job: 'Head of IT', company: 'Clinique du Parc', bio: 'Infrastructure, security and user support.' },
    { firstname: 'Jean', lastname: 'Dupont', job: 'Managing director', company: 'Dupont Sàrl', bio: 'Your partner since 1998.' },
  ],
}

export const DEMO_THEMES: { theme: string; color1: string; color2: string; font: string }[] = [
  { theme: 'modern', color1: '#1d4ed8', color2: '#0ea5e9', font: 'inter' },
  { theme: 'minimal', color1: '#0f766e', color2: '#14b8a6', font: 'system' },
  { theme: 'bold', color1: '#7c3aed', color2: '#ec4899', font: 'poppins' },
  { theme: 'elegant', color1: '#111827', color2: '#b45309', font: 'playfair' },
  { theme: 'aurora', color1: '#0ea5e9', color2: '#a855f7', font: 'inter' },
  { theme: 'legacy', color1: '#0288d1', color2: '#64b5f6', font: 'system' },
]

export function demoCard(index: number, lang: string): PublicCard {
  const th = DEMO_THEMES[index % DEMO_THEMES.length]
  const p = (lang === 'en' ? people.en : people.fr)[index % people.fr.length]
  const slug = (p.firstname + '.' + p.lastname).toLowerCase()
  return {
    ...base,
    theme: th.theme,
    color1: th.color1,
    color2: th.color2,
    font_family: th.font,
    data: {
      ...p,
      phones: [
        { type: 'mobile', value: '+41 79 123 45 67' },
        { type: 'work', value: '+41 22 345 67 89' },
      ],
      emails: [{ type: 'work', value: slug + '@example.ch' }],
      addresses: [{ type: 'work', street: 'Rue du Rhône', street_number: '12', zip: '1204', city: 'Genève', country: lang === 'en' ? 'Switzerland' : 'Suisse' }],
      website: 'https://www.example.ch',
      links: [{ label: lang === 'en' ? 'Book a meeting' : 'Prendre rendez-vous', url: 'https://www.example.ch/rdv' }],
      code: {
        channels: [
          { name: 'LinkedIn', link: 'https://www.linkedin.com/', label: '', input_prefix_label: 'URL' },
          { name: 'Instagram', link: '@example', label: '', input_prefix_label: '@' },
          { name: 'WhatsApp', link: '+41791234567', label: '', input_prefix_label: 'Phone' },
        ],
      },
      sharing: true,
      show_qr: false,
      show_directions: true,
    },
  }
}
