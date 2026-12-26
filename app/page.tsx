import App from './workbench/App'
import { loadWorkbenchData } from './workbench/server'

export default function HomePage() {
  return <App base={loadWorkbenchData()} />
}
