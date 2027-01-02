// scripts/generate-feed.mjs runs this file in plain Node.js, which doesn't know
// about the 'lib/' import alias, so use relative imports here.
import { readdir } from 'fs/promises'
import { join } from 'path'
import matter from 'gray-matter'
import { getRawFile } from './files.js'

export async function getArticles() {
  // First, get all files in content/announcements
  const files = await readdir(join(process.cwd(), 'content', 'announcements'));

  // Filter out any files which don't end in .md (e.g. vim .swp files)
  const mdFiles = files.filter(file => file.endsWith('.md'));

  // TODO: if this promise fails the error message is very confusing, but that only affects dev
  const paths = await Promise.all(
    mdFiles.map(async (file) => {
      const rawFileContents = await getRawFile(join('announcements', file));
      const { data } = matter(rawFileContents);
      const date = new Date(data.date);
      const slug = getSlug(date, data.slug)

      return {
        title: data.title,
        description: data.description,
        date: date,
        path: slug.join("/"),
        slug: slug,
        file: file,
      }
    }
  ))

  paths.sort((a, b) => new Date(b.date) - new Date(a.date))

  return paths
}

function getSlug(date, slug) {
  return [
    '' + date.getFullYear(),
    ('0' + (date.getMonth()+1)).slice(-2),
    ('0' + date.getDate()).slice(-2),
    slug,
  ]
}
