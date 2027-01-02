import assert from 'node:assert/strict'
import test from 'node:test'
import en from './locales/en-US.json' with { type: 'json' }
import id from './locales/id.json' with { type: 'json' }
import zhCN from './locales/zh-CN.json' with { type: 'json' }
import { formatLocale, i18n, i18nReady, resolveLanguage } from './i18n.js'

function keys(value, prefix = '') {
  return Object.entries(value).flatMap(([key, child]) => {
    const path = prefix ? `${prefix}.${key}` : key
    return typeof child === 'object'
      ? keys(child, path)
      : [path.replace(/_(zero|one|two|few|many|other)$/, '')]
  })
}

test('language selection prefers a saved locale and falls back by browser language', () => {
  assert.equal(resolveLanguage('en', ['id-ID']), 'en-US')
  assert.equal(resolveLanguage('en-GB', ['zh-CN']), 'en-US')
  assert.equal(resolveLanguage('id-ID', ['en-US']), 'id')
  assert.equal(resolveLanguage(undefined, ['fr-FR', 'id-ID']), 'id')
  assert.equal(resolveLanguage('zh-CN', ['en-US']), 'zh-CN')
  assert.equal(resolveLanguage(undefined, ['zh-Hans-CN', 'en-US']), 'zh-CN')
  assert.equal(resolveLanguage(undefined, ['zh-TW', 'en-US']), 'zh-CN')
  assert.equal(resolveLanguage('fr-FR', ['de-DE']), 'en-US')
})

test('all language catalogs have matching message keys', () => {
  const englishKeys = [...new Set(keys(en))].sort()
  assert.deepEqual([...new Set(keys(id))].sort(), englishKeys)
  assert.deepEqual([...new Set(keys(zhCN))].sort(), englishKeys)
})

test('date and number formatting follows the selected UI language', async () => {
  await i18nReady
  await i18n.changeLanguage('id')
  assert.equal(formatLocale(), 'id-ID')
  await i18n.changeLanguage('zh-CN')
  assert.equal(formatLocale(), 'zh-CN')
  await i18n.changeLanguage('en-US')
  assert.equal(formatLocale(), 'en-US')
})

test('translations preserve interpolation variables and use the intended script', () => {
  const variables = text => (text.match(/{{[^}]+}}/g) || []).sort()
  function check(source, translated, language) {
    for (const [key, value] of Object.entries(translated)) {
      if (typeof value === 'object') {
        check(source[key], value, language)
        continue
      }
      assert.ok(value.trim(), key)
      assert.deepEqual(variables(value), variables(source[key]), language + ' ' + key)
      if (language === 'id') assert.doesNotMatch(value, /[\p{Script=Han}，。]/u, key)
    }
  }
  check(en, id, 'id')
  check(en, zhCN, 'zh-CN')
})
