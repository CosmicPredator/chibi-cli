import { defineConfig } from 'vitepress'

export default defineConfig({
  title: 'Chibi for AniList',
  description: 'Agent-ready, local-first anime and manga tracking with AniList.',
  cleanUrls: true,
  lastUpdated: true,
  appearance: 'dark',
  head: [
    ['meta', { name: 'theme-color', content: '#10101d' }],
    ['meta', { property: 'og:type', content: 'website' }],
    ['meta', { property: 'og:title', content: 'Chibi for AniList' }],
    ['meta', { property: 'og:description', content: 'Git but for your anime lists. Agent ready.' }],
    ['meta', { property: 'og:url', content: 'https://chibi-cli.pages.dev/' }],
    ['meta', { property: 'og:image', content: 'https://chibi-cli.pages.dev/images/embed_banner.png' }],
    ['meta', { property: 'og:image:type', content: 'image/png' }],
    ['meta', { property: 'og:image:width', content: '1760' }],
    ['meta', { property: 'og:image:height', content: '894' }],
    ['meta', { property: 'og:image:alt', content: 'Chibi for AniList documentation banner' }],
    ['meta', { name: 'twitter:card', content: 'summary_large_image' }],
    ['meta', { name: 'twitter:image', content: 'https://chibi-cli.pages.dev/images/embed_banner.png' }],
  ],
  themeConfig: {
    logo: '',
    siteTitle: 'Chibi',
    search: { provider: 'local' },
    nav: [
      { text: 'Guide', link: '/guide/quick-start' },
      { text: 'Commands', link: '/guide/commands' },
      { text: 'MCP', link: '/guide/mcp' },
      {
        text: 'Releases',
        link: 'https://github.com/CosmicPredator/chibi-cli/releases',
      },
    ],
    sidebar: [
      {
        text: 'Start here',
        items: [
          { text: 'Welcome', link: '/' },
          { text: 'Quick start', link: '/guide/quick-start' },
          { text: 'Authentication', link: '/guide/authentication' },
          { text: 'Build from source', link: '/guide/build' },
        ],
      },
      {
        text: 'Everyday use',
        items: [
          { text: 'Browse your lists', link: '/guide/lists' },
          { text: 'Stage updates', link: '/guide/updates' },
          { text: 'Review and sync', link: '/guide/sync' },
          { text: 'Command reference', link: '/guide/commands' },
        ],
      },
      {
        text: 'More',
        items: [
          { text: 'MCP for agents', link: '/guide/mcp' },
          { text: 'Configuration and themes', link: '/guide/configuration' },
          { text: 'Troubleshooting', link: '/guide/troubleshooting' },
        ],
      },
    ],
    socialLinks: [
      { icon: 'github', link: 'https://github.com/CosmicPredator/chibi-cli' },
    ],
    footer: {
      message: 'Released under the GNU GPL v3 license.',
      copyright: 'Copyright © 2024-present Cosmic Predator',
    },
    editLink: {
      pattern: 'https://github.com/CosmicPredator/chibi-cli/edit/develop/docs/:path',
      text: 'Edit this page on GitHub',
    },
  },
})
