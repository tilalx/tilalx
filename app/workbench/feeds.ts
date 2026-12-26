import { timeAgo } from './format'
import type { Commit, Meme, Quote, Repo, StackItem } from './types'

const LANG_COLORS: Record<string, string> = {
  TypeScript: '#3178c6', JavaScript: '#f1e05a', Java: '#b07219', Vue: '#41b883', Python: '#3572a5',
  'C++': '#f34b7d', C: '#555555', 'C#': '#178600', CSS: '#563d7c', HTML: '#e34c26', Go: '#00add8',
  Rust: '#dea584', Shell: '#89e051', Kotlin: '#a97bff', Swift: '#f05138', Ruby: '#701516', PHP: '#4f5d95',
  Dart: '#00b4ab', Nix: '#7e7eff', HCL: '#844fba', Dockerfile: '#384d54', Groovy: '#4298b8',
}

// The server returns its cached pool; each visit gets its own random pick from it.
function sample<T>(pool: T[], count: number): T[] {
  const a = [...pool]
  for (let i = a.length - 1; i > 0; i--) {
    const j = Math.floor(Math.random() * (i + 1));
    [a[i], a[j]] = [a[j], a[i]]
  }
  return a.slice(0, count)
}

interface QuoteApiItem { content: string; author: string; tags: string }
interface MemeApiItem  { url?: string; preview?: string[]; title?: string; postLink?: string; subreddit?: string; author?: string; ups?: number }
interface GhRepo {
  name: string; description: string | null; language: string | null
  stargazers_count: number; pushed_at: string; fork: boolean; html_url: string
}

function cleanQuote(text: string | null | undefined): string {
  if (!text) return ''
  return text
    .replace(/^["'“”‘’]+|["'“”‘’]+$/g, '')
    .replace(/(\p{L})\$(\p{L})/gu, '$1’$2')
    .trim()
}

function parseTags(raw: string | null | undefined): string[] {
  if (!raw) return []
  return [...new Set(raw.replace(/^\[|\]$/g, '').split(',').map(t => t.trim()).filter(Boolean))]
}

function pickMemeUrl(preview: string[] | null | undefined, fallback: string | null | undefined, targetWidth = 500): string {
  if (preview?.length) {
    const sized = preview
      .map(p => { const m = p.match(/[?&]width=(\d+)/); return { url: p, w: m ? +m[1] : 0 } })
      .filter(p => p.w > 0)
      .sort((a, b) => a.w - b.w)
    if (sized.length) return (sized.find(p => p.w >= targetWidth) ?? sized.at(-1))!.url
  }
  return fallback || ''
}

export function toQuotes(json: unknown, count = 10): Quote[] {
  return sample((json ?? []) as QuoteApiItem[], count).map(q => ({
    content: cleanQuote(q.content), author: q.author, tags: parseTags(q.tags),
  }))
}

export function toMemes(json: unknown, count = 30): Meme[] {
  const memes = (json as { memes?: MemeApiItem[] | null } | null)?.memes ?? []
  return sample(memes
    .filter((m): m is MemeApiItem & { url: string } => !!m.url)
    .filter((m, i, all) => all.findIndex(x => x.url === m.url) === i), count)
    .map(m => ({
      url: m.url, thumb: pickMemeUrl(m.preview, m.url), title: m.title ?? '', postLink: m.postLink ?? m.url,
      subreddit: m.subreddit ?? '', author: m.author ?? '', ups: m.ups ?? 0,
    }))
}

function toRepos(json: unknown): Repo[] {
  return ((json ?? []) as GhRepo[]).map(r => ({
    name: r.name, description: r.description, language: r.language,
    stars: r.stargazers_count, pushed_at: r.pushed_at, fork: r.fork, url: r.html_url,
  }))
}

export function withLiveRepos(readme: string, repos: Repo[], count = 8): string {
  const recent = repos.slice(0, count)
  if (!recent.length) return readme
  const width = Math.max(...recent.map(r => r.name.length)) + 2
  const rows = recent.map(r => {
    const desc = (r.description ?? '').replace(/\s+/g, ' ').trim()
    const ago  = timeAgo(r.pushed_at)
    const meta = [r.language, r.fork && 'fork', ago === 'now' ? 'just now' : `${ago} ago`].filter(Boolean).join(' · ')
    const text = desc.length > 44 ? `${desc.slice(0, 43)}…` : desc
    return `${r.name.padEnd(width)}${text.padEnd(46)}${meta}`
  })
  return readme.replace(/(<!-- repos:start -->\n)[\s\S]*?(\n<!-- repos:end -->)/, `$1\`\`\`\n${rows.join('\n')}\n\`\`\`$2`)
}

export interface Feeds { quotes: Quote[]; memes: Meme[]; repos: Repo[]; stack: StackItem[]; commits: Commit[] }

export async function loadFeeds(): Promise<Feeds> {
  let json: Record<string, unknown> = {}
  try {
    const res = await fetch('/api/data', { cache: 'no-store' })
    if (res.ok) json = await res.json()
  } catch {}
  const repos = toRepos(json.repos)
  const stack = [...new Set(repos.flatMap(r => r.language ? [r.language] : []))]
    .map(name => ({ name, color: LANG_COLORS[name] ?? '#858585' }))
  return { quotes: toQuotes(json.quotes), memes: toMemes(json.memes), repos, stack, commits: (json.commits ?? []) as Commit[] }
}
