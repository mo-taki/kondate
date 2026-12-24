import type { NextConfig } from "next";
import { PHASE_DEVELOPMENT_SERVER } from "next/constants";

// Go の API サーバ（開発中の転送先）。docs/decisions/0005-dev-proxy.md を参照
const apiOrigin = process.env.API_ORIGIN ?? "http://localhost:8080";

const baseConfig: NextConfig = {
  // static export では Cache Components と Partial Prefetching が未対応のため、無効にする
  cacheComponents: false,
  partialPrefetching: false,
  turbopack: {
    rules: {
      "*.css": {
        loaders: ["@tailwindcss/turbopack"],
        as: "*.css",
      },
    },
  },
};

export default function config(phase: string): NextConfig {
  if (phase === PHASE_DEVELOPMENT_SERVER) {
    // 開発中だけ、/api へのリクエストを Go に転送する（static export では rewrites が使えない）
    return {
      ...baseConfig,
      async rewrites() {
        return [{ source: "/api/:path*", destination: `${apiOrigin}/api/:path*` }];
      },
    };
  }

  // 本番ビルドは static export。生成物は out/ に出力され、Go が配信する
  return { ...baseConfig, output: "export" };
}
