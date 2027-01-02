const siteUrl = process.env.NEXT_PUBLIC_DOMAIN_URL || 'https://cert-manager.io'

export const feedPath = '/announcements/feed.xml'

const xmlEntities = {
  '&': '&amp;',
  '<': '&lt;',
  '>': '&gt;',
  '"': '&quot;',
  "'": '&apos;'
}

function escapeXml(text = '') {
  return text.replace(/[&<>"']/g, (char) => xmlEntities[char])
}

// Renders articles, as returned by getArticles(), as an RSS 2.0 feed.
export function renderFeed(articles) {
  const items = articles.map(({ title, description, date, path }) => {
    const url = escapeXml(`${siteUrl}/announcements/${path}/`)
    return `    <item>
      <title>${escapeXml(title)}</title>
      <link>${url}</link>
      <guid>${url}</guid>
      <description>${escapeXml(description)}</description>
      <pubDate>${date.toUTCString()}</pubDate>
    </item>`
  })

  return `<?xml version="1.0" encoding="UTF-8"?>
<rss version="2.0" xmlns:atom="http://www.w3.org/2005/Atom">
  <channel>
    <title>cert-manager announcements</title>
    <link>${siteUrl}/announcements/</link>
    <description>News and announcements from the cert-manager project</description>
    <language>en</language>
    <atom:link href="${siteUrl}${feedPath}" rel="self" type="application/rss+xml"/>
${items.join('\n')}
  </channel>
</rss>
`
}
