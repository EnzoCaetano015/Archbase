import assert from "node:assert/strict"
import { readFile, stat } from "node:fs/promises"
import { createHash } from "node:crypto"
import { parse } from "yaml"
import {
  pages,
  navGroups,
  pageMap,
  docAliases,
  catalogFamilies,
  catalogGroups,
  catalogStats,
  catalogRules,
  skills,
  sourceUrl,
} from "../src/content.ts"

const site = new URL("../", import.meta.url)
const root = new URL("../../", import.meta.url)
const load = (file) => readFile(new URL(file, root))
assert.equal(new Set(pages.map((page) => page.slug)).size, pages.length)
for (const group of navGroups)
  for (const page of group.pages)
    assert(pageMap.has(page.slug), `Broken navigation: ${page.slug}`)
for (const page of pages) {
  assert.equal(
    new Set(page.sections.map((section) => section.id)).size,
    page.sections.length,
    `Duplicate anchors: ${page.slug}`,
  )
  const source = sourceUrl(page).split("/blob/main/")[1]
  await stat(new URL(source, root))
  const html = await readFile(
    new URL(`dist/docs/${page.slug}/index.html`, site),
    "utf8",
  )
  assert(
    html.includes(
      `<link rel="canonical" href="https://archbase.caetanodev.com/docs/${page.slug}"`,
    ),
  )
  assert(
    html.includes("<main>") && html.includes(page.title.replace(/&/g, "&amp;")),
    `Missing static content: ${page.slug}`,
  )
}
for (const [alias, target] of Object.entries(docAliases)) {
  const [slug, anchor] = target.split("#")
  const page = pageMap.get(slug)
  assert(page, `Broken alias ${alias}`)
  if (anchor)
    assert(
      page.sections.some((section) => section.id === anchor),
      `Broken alias anchor ${alias}: ${target}`,
    )
}
const patternIndex = parse((await load("registry/index.yaml")).toString()).patterns
const ruleIndex = parse((await load("registry/rules/index.yaml")).toString()).rules
assert.equal(catalogRules.length, ruleIndex.length)
assert.equal(catalogStats.patterns, patternIndex.length)
assert.equal(catalogStats.rules, ruleIndex.length)
assert.equal(catalogStats.variants, catalogFamilies.length)
const catalogNav = navGroups.flatMap(group => group.pages.map(page => page.slug))
const grouped = catalogGroups.flatMap(group => group.slugs)
assert.equal(new Set(grouped).size, catalogFamilies.length, "Catalog grouping loses or duplicates variants")
assert.equal(grouped.length, catalogFamilies.length)
const representedRules = new Set(catalogFamilies.flatMap(family => family.rules))
assert.deepEqual([...representedRules].sort(), ruleIndex.map(rule => rule.id).sort())
const representedPatterns = new Set(catalogRules.flatMap(rule => rule.examples.map(example => example.patternId)))
assert.deepEqual([...representedPatterns].sort(), patternIndex.map(pattern => pattern.id).sort())
for (const family of catalogFamilies)
  for (const id of family.rules) {
    assert(catalogRules.some((rule) => rule.id === id))
    assert(catalogNav.includes(`catalog-${family.slug}`), `Missing variant navigation: ${family.slug}`)
    const html = await readFile(new URL(`dist/docs/catalog-${family.slug}/index.html`, site), "utf8")
    const rule = catalogRules.find(rule => rule.id === id)
    for (const example of rule.examples) {
      assert(html.includes(example.patternId), `Static route omits ${example.patternId}`)
      assert(html.includes(example.source), `Static route omits ${example.source}`)
    }
  }
for (const page of pages) {
  for (const section of page.sections) {
    for (const link of section.links ?? []) {
      if (!link.href.startsWith("/docs/")) continue
      const [slug, anchor] = link.href.slice(6).split("#")
      const destination = pageMap.get(slug)
      assert(destination, `Broken guide link: ${link.href}`)
      if (anchor) assert(destination.sections.some(section => section.id === anchor), `Broken guide anchor: ${link.href}`)
    }
  }
}
const cursor = pageMap.get("cursor-agent")
assert(cursor && catalogNav.includes(cursor.slug), "Missing Cursor Agent guide")
const cursorStages = cursor.sections.map(section => section.id)
assert(cursorStages.indexOf("search") < cursorStages.indexOf("github"))
assert(cursorStages.indexOf("github") < cursorStages.indexOf("zip"))
const cursorImport = cursor.sections.find(section => section.id === "github").code
for (const step of ["Add Marketplace", "Import from GitHub", "Repository URL: https://github.com/EnzoCaetano015/Archbase", "Scope: User", "Personal → Archbase Agent → Install"])
  assert(cursorImport.includes(step), `Missing Cursor import step: ${step}`)
const cliText = JSON.stringify(pageMap.get("cli"))
for (const option of ["--verbose", "--debug", "--include", "--ignore", "--no-history", "--history", "--target", "--json", "arc mcp cursor"])
  assert(cliText.includes(option), `Missing CLI documentation: ${option}`)
let count = 0
for (const rule of catalogRules) {
  await stat(new URL(rule.source, root))
  await stat(new URL(rule.notesUrl.split("/blob/main/")[1], root))
  assert(rule.examples.length, `No examples for ${rule.id}`)
  for (const example of rule.examples) {
    const raw = await load(example.source)
    assert.equal(
      createHash("sha256").update(raw).digest("hex"),
      example.sha256,
      `Example drift: ${example.source}`,
    )
    assert(
      raw.toString("utf8").replace(/\r\n/g, "\n").includes(example.code),
      `Example differs: ${example.source}`,
    )
    count++
  }
}
assert.equal(skills.length, 11)
assert.equal(new Set(skills.map((skill) => skill.url)).size, 11)
for (const skill of skills) {
  assert.equal(skill.status, "Published")
  assert.match(
    skill.url,
    /^https:\/\/(www\.)?agensi\.io\/skills\/archbase-[a-z-]+$/,
  )
  assert(pageMap.has(skill.slug))
}
await stat(new URL("dist/assets/archbase-mark.svg", site))
console.log(
  `Checked ${pages.length} pages, ${Object.keys(docAliases).length} aliases, ${count} exact examples, and 11 listings.`,
)
