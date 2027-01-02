import i18next from 'i18next'
import { initReactI18next } from 'react-i18next'
import en from './locales/en-US.json' with { type: 'json' }
import id from './locales/id.json' with { type: 'json' }
import zhCN from './locales/zh-CN.json' with { type: 'json' }

const resources = {
  'en-US': { translation: en },
  id: { translation: id },
  'zh-CN': { translation: zhCN },
}
const languages = Object.keys(resources)

export function resolveLanguage(saved, preferred = []) {
  for (const candidate of [saved, ...preferred]) {
    if (typeof candidate !== 'string') continue
    const tag = candidate.toLowerCase().replaceAll('_', '-')
    const exact = languages.find((language) => language.toLowerCase() === tag)
    if (exact) return exact
    const language = tag.split('-')[0]
    if (language === 'zh') return 'zh-CN'
    if (language === 'en') return 'en-US'
    if (languages.includes(language)) return language
  }
  return 'en-US'
}

let saved
try {
  saved = globalThis.localStorage?.getItem('sim.language')
} catch {}

const preferred = globalThis.navigator?.languages ?? []
export const i18n = i18next.createInstance()
export const formatLocale = () => ({ id: 'id-ID', 'zh-CN': 'zh-CN' }[i18n.resolvedLanguage] || 'en-US')
i18n.use(initReactI18next)
i18n.on('languageChanged', (language) => {
  if (typeof document !== 'undefined') {
    document.documentElement.lang = language
    document.title = i18n.t('app.title', { lng: language })
  }
  try {
    globalThis.localStorage?.setItem('sim.language', language)
  } catch {}
})

export const i18nReady = i18n.init({
  resources,
  lng: resolveLanguage(saved, preferred),
  fallbackLng: 'en-US',
  supportedLngs: languages,
  interpolation: { escapeValue: false },
})
