declare module '*.ttf?url' {
  const url: string;
  // biome-ignore lint/style/noDefaultExport: the bundler gives a file URL as the default export.
  export default url;
}
