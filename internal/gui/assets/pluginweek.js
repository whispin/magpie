// the day in the reader's own calendar, which the daily pick turns on
function today() {
  const date = new Date();
  return Math.floor((date.getTime() - date.getTimezoneOffset() * 6e4) / 864e5);
}

export function picks(listings, { hotOf, byHot, entryOf }) {
  const downloaded = listings.filter((item) => !item.github && hotOf(item) > 0).sort(byHot);
  if (!downloaded.length) return null;
  // the day's: one of the community's most downloaded not installed yet, a
  // different one each day
  let pool = downloaded.filter((item) => item.community && !entryOf(item.package)).slice(0, 14);
  if (!pool.length) pool = downloaded.slice(0, 14);
  return { day: pool[today() % pool.length], downloaded: downloaded.slice(0, 5) };
}
