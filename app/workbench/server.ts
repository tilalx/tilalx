import fs   from 'fs'
import path from 'path'
import { execSync } from 'child_process'
import { README_PATH } from './paths'
import type { FileNode, GitStatus, WorkbenchData } from './types'

const ROOT = process.cwd()

// embed.go embeds the same files to serve their contents.
const ROOT_FILES = ['.dockerignore', '.gitignore', '.yarnrc.yml', 'Dockerfile', 'embed.go', 'Jenkinsfile', 'go.mod', 'next.config.ts', 'package.json', 'ReadMe.md', 'tsconfig.json']
const ROOT_DIRS  = ['.github', 'app', 'cmd', 'internal', 'public']
const IGNORE     = new Set(['node_modules', '.next', '.git', '.DS_Store'])

function compareEntries(a: FileNode, b: FileNode): number {
  if (a.type !== b.type) return a.type === 'folder' ? -1 : 1
  return a.name.localeCompare(b.name, undefined, { numeric: true, sensitivity: 'base' })
}

function scanDir(rel: string): FileNode[] {
  let entries: fs.Dirent[]
  try { entries = fs.readdirSync(path.join(/*turbopackIgnore: true*/ ROOT, rel), { withFileTypes: true }) }
  catch { return [] }
  return entries
    .filter(e => !IGNORE.has(e.name))
    .map((e): FileNode => {
      const p = `${rel}/${e.name}`
      return e.isDirectory()
        ? { name: e.name, path: p, type: 'folder', children: scanDir(p) }
        : { name: e.name, path: p, type: 'file' }
    })
    .sort(compareEntries)
}

function buildFileTree(): FileNode[] {
  const nodes: FileNode[] = []
  for (const dir of ROOT_DIRS) {
    if (fs.existsSync(path.join(/*turbopackIgnore: true*/ ROOT, dir))) nodes.push({ name: dir, path: dir, type: 'folder', children: scanDir(dir) })
  }
  for (const name of ROOT_FILES) {
    if (fs.existsSync(path.join(/*turbopackIgnore: true*/ ROOT, name))) nodes.push({ name, path: name, type: 'file' })
  }
  return nodes.sort(compareEntries)
}

function git(args: string): string {
  try { return execSync(`git ${args}`, { cwd: ROOT, encoding: 'utf8', stdio: ['ignore', 'pipe', 'ignore'] }).trim() }
  catch { return '' }
}

function gitStatus(): Record<string, GitStatus> {
  const out: Record<string, GitStatus> = {}
  for (const line of git('status --porcelain -uall').split('\n').filter(Boolean)) {
    const code = line.slice(0, 2)
    const file = line.slice(3).split(' -> ').pop()!.replace(/^"|"$/g, '').replace(/\/$/, '')
    out[file] = code === '??' ? 'U' : code.includes('A') ? 'A' : code.includes('D') ? 'D' : 'M'
  }
  return out
}

// Runs at build time; the browser adds the feeds.
export function loadWorkbenchData(): WorkbenchData {
  return {
    tree:   buildFileTree(),
    files:  { [README_PATH]: fs.readFileSync(path.join(/*turbopackIgnore: true*/ ROOT, README_PATH), 'utf8') },
    git:    gitStatus(),
    branch: git('rev-parse --abbrev-ref HEAD') || 'main',
    loaded: false, repos: [], stack: [], quotes: [], memes: [], commits: [],
  }
}
