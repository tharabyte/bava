/**
 * Writes the list of licences beside the app's other public files. Run after
 * a package is added, updated or removed: `npm run licences`.
 */
import { writeFileSync } from 'node:fs';
import { LICENCES_FILE, licences } from './licences.ts';

writeFileSync(new URL(`../public/${LICENCES_FILE}`, import.meta.url), licences());
