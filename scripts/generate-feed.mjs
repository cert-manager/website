// Writes the announcements RSS feed into the static export in out/.
// Runs after `next build`, see "postbuild" in package.json.
import { writeFile } from 'fs/promises'
import { join } from 'path'
import { getArticles } from '../lib/articles.js'
import { feedPath, renderFeed } from '../lib/feed.js'

await writeFile(
  join(process.cwd(), 'out', feedPath),
  renderFeed(await getArticles())
)
