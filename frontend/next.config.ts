import type { NextConfig } from 'next';
import createNextIntlPlugin from 'next-intl/plugin';

const withNextIntl = createNextIntlPlugin('./src/i18n/request.ts');

// Where the Next.js server forwards /api/* calls. The browser only talks to the frontend origin,
// so the refresh-token cookie stays first-party. Read at build time (Docker build arg).
const backendUrl = process.env.BACKEND_INTERNAL_URL ?? 'http://localhost:8080';

const nextConfig: NextConfig = {
  output: 'standalone',
  poweredByHeader: false,
  experimental: {
    // Journal chart images are uploaded through the /api rewrite; the proxy keeps only the first 10 MB of a
    // body by default. Keep this above JOURNAL_MAX_IMAGE_MB (at most 20). The timeout covers the AI calls,
    // which wait for the model.
    proxyClientMaxBodySize: '25mb',
    proxyTimeout: 600_000,
  },
  async rewrites() {
    return [{ source: '/api/:path*', destination: `${backendUrl}/api/:path*` }];
  },
};

export default withNextIntl(nextConfig);
