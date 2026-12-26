'use client'

import { useEffect, useLayoutEffect, useMemo, useState } from 'react'
import Workbench from './Workbench'
import { loadFeeds, withLiveRepos } from './feeds'
import type { Feeds } from './feeds'
import { README_PATH } from './paths'
import { DEFAULT_SETTINGS, SETTINGS_COOKIE, parseSettings } from './settings'
import type { Settings } from './settings'
import type { WorkbenchData } from './types'

// The page is static: it renders with the defaults, then picks up the visitor's settings and the live feeds.
export default function App({ base }: { base: WorkbenchData }) {
  const [settings, setSettings] = useState<Settings | null>(null)
  const [feeds, setFeeds]       = useState<Feeds | null>(null)

  useLayoutEffect(() => {
    const raw = document.cookie.split('; ').find(c => c.startsWith(`${SETTINGS_COOKIE}=`))
    if (raw) setSettings(parseSettings(raw.slice(SETTINGS_COOKIE.length + 1)))
  }, [])
  useEffect(() => { loadFeeds().then(setFeeds) }, [])

  const data = useMemo(() => feeds
    ? { ...base, ...feeds, loaded: true, files: { [README_PATH]: withLiveRepos(base.files[README_PATH], feeds.repos) } }
    : base, [base, feeds])

  return <Workbench key={settings ? 'saved' : 'default'} data={data} initialSettings={settings ?? DEFAULT_SETTINGS} />
}
