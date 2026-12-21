// A remark plugin for `npm run check:anchors`.
//
// remark-validate-links only treats Markdown headings as link targets. Some
// pages define targets in raw HTML, such as `<h3 id="verify">` or the
// generated API reference. This plugin registers every HTML `id` in a file as
// a target, using the `data.hProperties.id` field that remark-validate-links
// reads.
//
// The lower-case form is registered too, because remark-validate-links
// lower-cases the fragment of every link before it looks for the target.
export default function remarkHtmlIds() {
  return (tree, file) => {
    for (const [, id] of String(file).matchAll(/\sid=["']([^"']+)["']/g)) {
      for (const target of new Set([id, id.toLowerCase()])) {
        tree.children.push({ type: 'html', value: '', data: { hProperties: { id: target } } });
      }
    }
  };
}
