// The sponsors' own links on usemagpie.ai's "Sponsored by" and in the
// READMEs' Sponsors row. Both pages link directly, without recording the
// visit or attaching attribution. Legacy /go links still redirect here.
//
//   id     a-z, 0-9 and "-"; the same as the sponsor's partners.js id when
//          it has an in-app seat too (whose /go links are keys and site)
//   home   where the home page's card sends the browser
//   readme where the READMEs' logo sends it (README.md, README.zh-CN.md)
//
// A link stays here after its seat ends: a copy of the README or the page
// may still point at it. A home seat that ended says so with homeEnded, so
// the page need not show it.
export const SPONSORS = [
  { id: "yylx", home: "https://yylx.io/" },
  { id: "apinebula", home: "https://apinebula.ai/", readme: "https://apinebula.ai/" },
  { id: "zerotoken", readme: "https://zzq.si/" },
  { id: "kimi", readme: "https://www.kimi.ai/code" },
  { id: "kimi-cn", readme: "https://www.kimi.com/code" },
  { id: "apikeyfan", readme: "https://apikey.fan/" },
  { id: "wandapi", readme: "https://wandapi.ai/" },
  { id: "fastai", home: "https://www.fastaitoken.com/register", homeEnded: "2026-11-26" },
  { id: "soleapi", home: "https://soleapi.com/", homeEnded: "2026-11-27" },
  { id: "aigocode", home: "https://www.aigocode.net/", readme: "https://www.aigocode.net/" },
  { id: "modelgo", home: "https://modelgo.ai/", readme: "https://modelgo.ai/" },
  { id: "x6ai", readme: "https://x6.ai/" },
  { id: "ccodes", home: "https://www.ccodes.dev/", readme: "https://www.ccodes.dev" },
];
