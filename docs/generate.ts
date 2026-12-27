// Writes one docs page per feature from src/<id>/devcontainer-feature.json into
// docs/content/features, plus an index listing every feature. The docs site runs it before copying
// docs/content. Each page carries the newest commit of the files it is written from as its last change.
import { execFileSync } from "node:child_process"
import { mkdirSync, readdirSync, readFileSync, rmSync, writeFileSync } from "node:fs"

type Option = { default?: string | boolean; description?: string; proposals?: string[]; enum?: string[] }
type Secret = { name: string; inject: string[]; methods?: string[]; paths?: string[]; helper?: string[] }
type KeyEndpoint = { url: string; field: string }
type SignIn = { name: string; token: string; revoke?: string; standins?: boolean; keys?: KeyEndpoint[]; description?: string }
type Entry = { name: string; ports?: number[]; value?: string; target?: string; secrets?: Secret[]; kind?: string; description?: string }
type Feature = {
  id: string
  version: string
  name: string
  description: string
  documentationURL: string
  options?: Record<string, Option>
  customizations?: {
    ase?: { icon?: string }
    o3s?: { build?: Entry[]; run?: Entry[]; job?: Entry[]; oauth?: SignIn[]; env?: Entry[]; files?: Entry[]; keys?: Entry[] }
    vscode?: { extensions?: string[] }
  }
}

const registry = "ghcr.io/agentic-software-engineers/devcontainer-features"
const out = "docs/content/features"

// text in a table cell: MDX reads braces and angle brackets, tables split on pipes
const text = (s = "") => s.replace(/[{}|]/g, "\\$&").replace(/</g, "&lt;")
const code = (s: unknown) => `\`${String(s).replace(/\|/g, "\\|")}\``
const table = (head: string[], rows: string[][]) =>
  [`| ${head.join(" | ")} |`, `|${head.map(() => "---").join("|")}|`, ...rows.map((r) => `| ${r.join(" | ")} |`)].join("\n")

// the hosts one phase reaches, as a table
const hosts = (entries: Entry[]) =>
  table(
    ["Host", "Ports", "Secrets", "For"],
    entries.map((h) => [
      code(h.name),
      (h.ports ?? []).join(", "),
      (h.secrets ?? []).map((s) => `${code(s.name)} in ${s.inject.map(code).join(", ")}`).join(", "),
      text(h.description),
    ]),
  )

// the file a feature's page is written from
const metadata = (id: string) => `src/${id}/devcontainer-feature.json`

const git = (...args: string[]) => execFileSync("git", args, { encoding: "utf8" }).trim()

// Date pages from the full history, so each page takes the commit that last changed its own inputs
if (git("rev-parse", "--is-shallow-repository") === "true") {
  throw new Error("docs/generate.ts needs the full git history to date each page, as from git clone without --depth")
}

// the commit time of the newest commit that touched any of the files, in ISO 8601
const lastmod = (files: string[]) => {
  const date = git("log", "-1", "--format=%cI", "--", ...files)
  // Take the date of a committed input, and stop on files git has yet to record
  if (date === "") {
    throw new Error(`docs/generate.ts needs a commit of ${files.join(", ")} to date its page`)
  }
  return date
}

// list the features by the name readers see, the order the README uses too
const features: Feature[] = readdirSync("src")
  .map((id) => JSON.parse(readFileSync(metadata(id), "utf8")))
  .sort((a: Feature, b: Feature) => a.name.localeCompare(b.name))

rmSync(out, { recursive: true, force: true })
mkdirSync(out, { recursive: true })

// Write each feature's page
for (const f of features) {
  const major = f.version.split(".")[0]
  const options = Object.entries(f.options ?? {})
  const o3s = f.customizations?.o3s ?? {}
  const extensions = f.customizations?.vscode?.extensions ?? []
  const page = [
    "---",
    `title: ${JSON.stringify(f.name)}`,
    `description: ${JSON.stringify(f.description)}`,
    `lastmod: ${JSON.stringify(lastmod([metadata(f.id)]))}`,
    // the tool's simple-icons mark, which the docs site shows beside the page in its sidebar
    ...(f.customizations?.ase?.icon ? [`icon: ${JSON.stringify(`simple-icons:${f.customizations.ase.icon}`)}`] : []),
    "---",
    "",
    "## Usage",
    "",
    '```json title=".devcontainer/devcontainer.json"',
    JSON.stringify({ features: { [`${registry}/${f.id}:${major}`]: {} } }, null, 2),
    "```",
    "",
    `Version ${code(f.version)}, see the [changelog](${f.documentationURL}/CHANGELOG.md) for what changed.`,
  ]

  // List the options of a feature that has any
  if (options.length) {
    page.push(
      "",
      "## Options",
      "",
      table(
        ["Option", "Default", "Description"],
        options.map(([name, o]) => [code(name), o.default === "" || o.default === undefined ? "" : code(o.default), text(o.description)]),
      ),
    )
  }

  // each customization shows only when the feature sets it, the section only when one does
  const hasO3s = Boolean(
    o3s.build?.length || o3s.run?.length || o3s.job?.length || o3s.oauth?.length || o3s.env?.length || o3s.files?.length || o3s.keys?.length,
  )
  // Open the section for a feature with a customization
  if (hasO3s || extensions.length) page.push("", "## Customizations", "")
  // Head the o3s part for a feature with o3s metadata
  if (hasO3s) page.push("### Open Secure Software Suite", "")
  // List the hosts of the build
  if (o3s.build?.length) page.push("The hosts its install reaches while the image builds:", "", hosts(o3s.build), "")
  // List the hosts of the run
  if (o3s.run?.length) page.push("The hosts the tool reaches while the container runs:", "", hosts(o3s.run), "")
  // List the hosts of the jobs
  if (o3s.job?.length) page.push("The hosts its jobs reach on the host:", "", hosts(o3s.job), "")
  // List the sign-ins
  if (o3s.oauth?.length) {
    page.push(
      "The sign-ins whose tokens stay on the host, each reaching the container as a stand-in where stand-ins are on. A key a sign-in mints stays on the host too, with a stand-in in the field of the answer its endpoint names:",
      "",
      table(
        ["Sign-in", "Token", "Revoke", "Stand-ins", "Keys", "For"],
        o3s.oauth.map((s) => [
          code(s.name),
          code(s.token),
          s.revoke ? code(s.revoke) : "",
          s.standins === false ? "off" : "on",
          (s.keys ?? []).map((k) => `${code(k.field)} from ${code(k.url)}`).join(", "),
          text(s.description),
        ]),
      ),
      "",
    )
  }
  // List the variables
  if (o3s.env?.length) {
    page.push(
      "The variables that set its defaults:",
      "",
      table(["Variable", "Value", "For"], o3s.env.map((e) => [code(e.name), code(e.value), text(e.description)])),
      "",
    )
  }
  // List the config files
  if (o3s.files?.length) {
    page.push(
      "The config files it reads:",
      "",
      table(["File", "Path", "For"], o3s.files.map((e) => [code(e.name), code(e.target), text(e.description)])),
      "",
    )
  }

  // List the keys
  if (o3s.keys?.length) {
    page.push(
      "The keys it uses, which stay on the host:",
      "",
      table(["Key", "Kind"], o3s.keys.map((e) => [code(e.name), code(e.kind)])),
      "",
    )
  }

  // List the VS Code extensions
  if (extensions.length) {
    page.push(
      "### VS Code",
      "",
      "The extensions it installs:",
      "",
      ...extensions.map((e) => `- [${code(e)}](https://marketplace.visualstudio.com/items?itemName=${e})`),
      "",
    )
  }

  writeFileSync(`${out}/${f.id}.mdx`, `${page.join("\n").trimEnd()}\n`)
}

writeFileSync(
  `${out}/index.mdx`,
  [
    "---",
    "title: Features",
    "description: Agents, languages and tools you can rely on.",
    `lastmod: ${JSON.stringify(lastmod(features.map((f) => metadata(f.id))))}`,
    "---",
    "",
    table(
      ["Feature", "Description"],
      features.map((f) => [`[${text(f.name)}](./${f.id}.mdx)`, text(f.description)]),
    ),
    "",
  ].join("\n"),
)

writeFileSync(`${out}/meta.json`, `${JSON.stringify({ title: "Features", pages: features.map((f) => f.id) }, null, 2)}\n`)
