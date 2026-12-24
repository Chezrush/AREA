declare module '*.ttf?url' {
  const url: string;
  // biome-ignore lint/style/noDefaultExport: the bundler gives a file URL as the default export.
  export default url;
}

declare module '*.png' {
  const source: import('react-native').ImageSourcePropType;
  // biome-ignore lint/style/noDefaultExport: the bundler gives the asset as the default export.
  export default source;
}
