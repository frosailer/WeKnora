#!/usr/bin/env node
/**
 * ZS-01：把前端语言文件里的品牌名 WeKnora 替换为 智源 / ZSource。
 *
 * 幂等：重复执行不会二次改写；支持 --check 只检查残留、不写文件。
 * 用途：上游升级后 i18n 文件会被覆盖，合并完直接跑一次即可重放改动。
 *
 * 用法：
 *   node docs/customization/tools/rebrand-i18n.mjs           # 执行替换
 *   node docs/customization/tools/rebrand-i18n.mjs --check   # 只报告残留
 */
import fs from 'node:fs'
import path from 'node:path'
import { fileURLToPath } from 'node:url'

const here = path.dirname(fileURLToPath(import.meta.url))
const LOCALES = path.resolve(here, '../../../frontend/src/i18n/locales')

/** 这些片段里的 WeKnora 是协议/头/仓库名，必须原样保留。 */
const PROTECTED = ['X-WeKnora', 'Tencent/WeKnora', 'WeKnora_settings', 'WeKnora_theme']

/** 替换规则：顺序敏感，长的组合词必须先于裸词。 */
const RULES = {
  'zh-CN.ts': [
    ['WeKnoraCloud', '智源云'],
    ['WeKnora Cloud', '智源云'],
    ['WeKnora 助手', '智源助手'],
    ['WeKnora Skill', '智源技能'],
    ['WeKnora CLI', '智源 CLI'],
    ['WeKnora Desktop', '智源桌面版'],
    ['WeKnora standard template', '智源标准模板'],
    ['WeKnora desktop template', '智源桌面模板'],
    ['WeKnora', '智源'],
  ],
  'en-US.ts': [
    ['WeKnoraCloud', 'ZSource Cloud'],
    ['WeKnora Cloud', 'ZSource Cloud'],
    ['WeKnora Assistant', 'ZSource Assistant'],
    ['WeKnora assistant', 'ZSource assistant'],
    ['WeKnora Skill', 'ZSource Skill'],
    ['WeKnora CLI', 'ZSource CLI'],
    ['WeKnora Desktop', 'ZSource Desktop'],
    ['WeKnora standard template', 'ZSource standard template'],
    ['WeKnora desktop template', 'ZSource desktop template'],
    ['WeKnora', 'ZSource'],
  ],
}

/** 中文排版：去掉品牌词与中文之间的多余空格（ASCII 词如 CLI 前保留）。 */
const ZH_TIDY = [
  [/智源云 (?=[\u4e00-\u9fa5])/g, '智源云'],
  [/智源 (?=[\u4e00-\u9fa5])/g, '智源'],
  [/(?<=[\u4e00-\u9fa5，。、：；？！“”（）]) 智源/g, '智源'],
]

function protect(text) {
  const restore = []
  let out = text
  for (const token of PROTECTED) {
    const index = restore.length
    const sentinel = `\u0000${index}\u0000`
    restore.push([sentinel, token])
    out = out.split(token).join(sentinel)
  }
  return { out, restore }
}

function unprotect(text, restore) {
  let out = text
  for (const [sentinel, token] of restore) out = out.split(sentinel).join(token)
  return out
}

function rebrand(file, text) {
  const rules = RULES[file]
  if (!rules) throw new Error(`no rules for ${file}`)
  const { out, restore } = protect(text)
  let next = out
  for (const [from, to] of rules) next = next.split(from).join(to)
  if (file.startsWith('zh')) {
    for (const [pattern, to] of ZH_TIDY) next = next.replace(pattern, to)
  }
  return unprotect(next, restore)
}

function residualLines(text) {
  const hits = []
  text.split(/\r?\n/).forEach((line, i) => {
    let stripped = line
    for (const token of PROTECTED) stripped = stripped.split(token).join('')
    if (stripped.includes('WeKnora')) hits.push(`  ${i + 1}: ${line.trim()}`)
  })
  return hits
}

const checkOnly = process.argv.includes('--check')
let changed = 0
let residual = 0

for (const file of Object.keys(RULES)) {
  const target = path.join(LOCALES, file)
  const before = fs.readFileSync(target, 'utf8')
  const after = rebrand(file, before)
  if (!checkOnly && after !== before) {
    fs.writeFileSync(target, after, 'utf8')
    changed += 1
    console.log(`updated ${path.relative(process.cwd(), target)}`)
  }
  const hits = residualLines(after)
  if (hits.length) {
    residual += hits.length
    console.log(`\n${file}: ${hits.length} residual "WeKnora"`)
    console.log(hits.join('\n'))
  }
}

if (checkOnly) {
  console.log(residual === 0 ? '\nOK: no visible WeKnora left in locales.' : `\nFAIL: ${residual} residual lines.`)
  process.exit(residual === 0 ? 0 : 1)
}

console.log(`\ndone. files changed: ${changed}, residual lines: ${residual}`)
