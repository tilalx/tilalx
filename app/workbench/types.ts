export interface FileNode {
  name: string
  path: string
  type: 'file' | 'folder'
  children?: FileNode[]
}

export type GitStatus = 'M' | 'U' | 'A' | 'D'

export interface Repo {
  name: string
  description: string | null
  language: string | null
  stars: number
  pushed_at: string
  fork: boolean
  url: string
}

export interface StackItem { name: string; color: string }
export interface Quote { content: string; author: string; tags: string[] }
export interface Meme { url: string; thumb: string; title: string; postLink: string; subreddit: string; author: string; ups: number }

export interface Commit {
  sha: string
  html_url: string
  commit: { message: string; author: { name: string; date: string } }
}

export interface WorkbenchData {
  tree: FileNode[]
  files: Record<string, string>
  git: Record<string, GitStatus>
  branch: string
  /** False until the feeds below have been fetched. */
  loaded: boolean
  repos: Repo[]
  stack: StackItem[]
  quotes: Quote[]
  memes: Meme[]
  commits: Commit[]
}

export type EditorInput =
  | { type: 'file'; path: string }
  | { type: 'preview'; path: string }
  | { type: 'welcome' }
  | { type: 'settings' }
  | { type: 'extension'; name: string }
  | { type: 'memes' }
  | { type: 'quotes' }
  | { type: 'contributions' }

export interface Tab { id: string; input: EditorInput; preview: boolean }
export interface Group { id: number; tabs: Tab[]; active: string | null; mru: string[] }

export interface SearchMatch { line: number; text: string; start: number; end: number }
export interface SearchResult { path: string; matches: SearchMatch[] }
