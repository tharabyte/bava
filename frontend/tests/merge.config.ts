// Joins the blob reports a split run's parts left (tests/playwright.config.ts)
// into one HTML report and the orphan list, as one whole run would have.
export default {
  testDir: '.',
  reporter: [['list'], ['html', { outputFolder: './.results/report', open: 'never' }], ['./harness/orphans.ts']],
};
