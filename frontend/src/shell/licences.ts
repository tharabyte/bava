/**
 * The licences the app carries among its own files: bava's and its packages'
 * (`frontend/tooling/licences.ts` writes that list), then the product logos'.
 */
const FILES = ['/LICENCES.txt', '/LOGO-LICENCES.txt'];

export async function readLicences(read: typeof fetch = fetch): Promise<string> {
  const texts = await Promise.all(
    FILES.map(async (file) => {
      const answer = await read(file);
      if (!answer.ok) throw new Error(`${file}: ${answer.status}`);
      return (await answer.text()).trim();
    }),
  );
  return texts.join('\n\n');
}
