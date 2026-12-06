/** The folder of a Space that holds its attachments, from the Space's root. */
export const ATTACHMENTS_FOLDER = '.bava/attachments';

/** The attachments folder as a path's prefix. */
export const ATTACHMENTS = `${ATTACHMENTS_FOLDER}/`;

/**
 * A page of the Space with its text, as the file side lists it.
 * `unreadable`: its canvas could not be read. `pictures`: the files its
 * canvas shows when that is not in `text`, as for the open page, read from
 * the editor.
 */
export type PageText = { name: string; path: string; text: string; unreadable?: boolean; pictures?: string[] };

/** A link's file name as the user reads it: decoded, or as written when it does not decode. */
export function decodeName(name: string): string {
  try {
    return decodeURIComponent(name);
  } catch {
    return name;
  }
}
