/**
 * Rendered SVG, with anything that would reach outside the app taken out.
 *
 * bava makes no network call the user did not configure (`CLAUDE.md`,
 * non-negotiable 1). D2 puts a remote URL straight into its output for
 * `icon:` and `link:`, so injecting a preview into the webview would fetch
 * that icon as the user types, and a click on a linked shape could navigate
 * the app window away from the app.
 *
 * A reference inside the document (`#shape-1`) is what the diagram is made of
 * and stays, as does a PNG carried as data. What goes is anything else with a
 * scheme, and anything protocol-relative, and in a style any import, image set
 * or url() not within the document or its data: the only references left
 * point at the document itself.
 */

/**
 * `href`, `xlink:href`, `src` or `srcset` whose value is not a fragment, nor a
 * PNG, JPEG, GIF or WebP picture carried as base64 data: a canvas picture or
 * a custom icon's picture in an export's preview, whose bytes are in the
 * document already.
 */
const REMOTE_REF = /\s(?:xlink:)?(?:href|srcset|src)\s*=\s*(?:"(?!data:image\/(?:png|jpeg|gif|webp);base64,[A-Za-z0-9+/=]*")[^"#][^"]*"|'(?!data:image\/(?:png|jpeg|gif|webp);base64,[A-Za-z0-9+/=]*')[^'#][^']*')/gi;

/** A stylesheet import, in any case: it is a fetch. */
const CSS_IMPORT = /@import\b[^;]*;?/gi;

/** A url() in a style that points neither within the document nor at data it carries. */
const CSS_REMOTE_URL = /url\(\s*(?!['"]?\s*(?:#|data:))[^)]*\)/gi;

/** An image set takes addresses without url(). */
const CSS_IMAGE_SET = /(?:-webkit-)?image-set\s*\([^)]*\)/gi;

/** An anchor wrapping part of the drawing; its contents are kept. */
const LINK_TAGS = /<a\b[^>]*>|<\/a>/gi;

/**
 * `svg` with remote references removed, for injecting into the page.
 *
 * The drawing is untouched: only the attributes that would cause a fetch or a
 * navigation go, and an `<a>` wrapper is unwrapped rather than dropped, so
 * the shape inside it is still drawn.
 */
export function withoutRemoteRefs(svg: string): string {
  return svg
    .replace(REMOTE_REF, '')
    .replace(LINK_TAGS, '')
    .replace(CSS_IMPORT, '')
    .replace(CSS_IMAGE_SET, 'none')
    .replace(CSS_REMOTE_URL, 'none');
}
