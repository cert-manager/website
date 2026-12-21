import { visit } from 'unist-util-visit'

// A remark plugin for `npm run check:anchors`.
//
// remark-validate-links only treats Markdown headings as link targets. Some
// pages define targets in raw HTML, such as `<h3 id="verify">` or the
// generated API reference. This plugin registers every HTML `id` and `name` in
// a file as a target, using the `data.hProperties.id` field that
// remark-validate-links reads. It only looks at HTML nodes, so an `id` in a code
// sample does not count.
//
// The lower-case form is registered too, because remark-validate-links
// lower-cases the fragment of every link before it looks for the target.
export default function remarkHtmlIds() {
  return (tree) => {
    const ids = []
    visit(tree, 'html', (node) => {
      for (const [, id] of node.value.matchAll(/\s(?:id|name)=["']([^"']+)["']/g)) ids.push(id)
    })
    for (const id of ids) {
      for (const target of new Set([id, id.toLowerCase()])) {
        tree.children.push({ type: 'html', value: '', data: { hProperties: { id: target } } });
      }
    }
  };
}
