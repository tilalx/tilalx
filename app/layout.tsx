import type { ReactNode } from 'react'
import type { Metadata, Viewport } from 'next'
import './workbench/vendor/codicon.css'
import '@xterm/xterm/css/xterm.css'
import './workbench/workbench.css'
import './workbench/components.css'
import './workbench/editors/markdown-preview.css'
import { THEMES, themeCssVars } from './workbench/theme'
import type { ThemeId } from './workbench/theme'
import { SETTINGS_COOKIE } from './workbench/settings'

export const viewport: Viewport = {
  width: 'device-width',
  initialScale: 1,
}

export const metadata: Metadata = {
  title: 'tilalx',
  description: 'Personal page — Tilo Alexander',
  icons: { icon: '/favicon.svg', shortcut: '/favicon.svg' },
  manifest: '/manifest.json',
}

const themeCss = (id: ThemeId) => Object.entries({ ...themeCssVars(THEMES[id]), 'color-scheme': THEMES[id].type }).map(([k, v]) => `${k}:${v}`).join(';')
const css = `:root{${themeCss('dark-modern')}}:root[data-theme=light]{${themeCss('light-modern')}}`

// Runs before the first paint, so a saved light theme does not flash dark.
const script = `try{var m=document.cookie.match(/(?:^|; )${SETTINGS_COOKIE}=([^;]*)/);if(m&&JSON.parse(decodeURIComponent(m[1]))['workbench.colorTheme']==='light-modern')document.documentElement.dataset.theme='light'}catch(e){}`

export default function RootLayout({ children }: { children: ReactNode }) {
  return (
    <html lang="en" data-theme="dark" suppressHydrationWarning>
      <head>
        <style dangerouslySetInnerHTML={{ __html: css }} />
        <script dangerouslySetInnerHTML={{ __html: script }} />
      </head>
      <body>{children}</body>
    </html>
  )
}
