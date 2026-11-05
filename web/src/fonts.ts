// Fontsource packages carry the original SIL Open Font License; only these latin faces ship.
export const FONT_SOURCES:Record<string,string>={
  "/fonts/bricolage-grotesque.woff2":"@fontsource-variable/bricolage-grotesque/files/bricolage-grotesque-latin-wght-normal.woff2",
  "/fonts/dm-sans.woff2":"@fontsource-variable/dm-sans/files/dm-sans-latin-wght-normal.woff2",
  "/fonts/dm-mono-400.woff2":"@fontsource/dm-mono/files/dm-mono-latin-400-normal.woff2",
  "/fonts/dm-mono-500.woff2":"@fontsource/dm-mono/files/dm-mono-latin-500-normal.woff2",
  "/fonts/instrument-serif-italic.woff2":"@fontsource/instrument-serif/files/instrument-serif-latin-400-italic.woff2",
};
export type FontAssets=Record<string,{body:string;type:string}>;
export function fontResponse(request:Request,assets:FontAssets):Response|null{
  if(request.method!=="GET"&&request.method!=="HEAD")return null;
  const asset=assets[new URL(request.url).pathname];if(!asset)return null;
  const body=Uint8Array.from(atob(asset.body),char=>char.charCodeAt(0));
  return new Response(request.method==="HEAD"?null:body,{headers:{"content-type":asset.type,"cache-control":"public, max-age=86400","x-content-type-options":"nosniff","cross-origin-resource-policy":"same-origin"}});
}
