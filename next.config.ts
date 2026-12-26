import type { NextConfig } from 'next'

const nextConfig: NextConfig = {
  agentRules: false,
  devIndicators: false,
  // The build is a static export served by cmd/server. In development, run it next to `yarn dev` with `yarn api`.
  ...(process.env.NODE_ENV === 'production'
    ? { output: 'export' }
    : { rewrites: async () => [{ source: '/api/:path*', destination: 'http://localhost:3001/api/:path*' }] }),
}

export default nextConfig
