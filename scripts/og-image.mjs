// Makes public/og.png, the image of a link preview of each page, from
// src/assets/og.svg and the logo src/assets/logo.svg, with sharp.
// scripts/prepare.mjs runs it before each build. The image is not committed.
// See docs/DISCOVERY.md.
//
//   node scripts/og-image.mjs

import sharp from "sharp";
import { join } from "node:path";

const root = new URL("..", import.meta.url).pathname;
const assets = join(root, "src", "assets");

// the logo is 300 high, above the line of go get
const logo = await sharp(join(assets, "logo.svg"), { density: 300 })
  .resize({ height: 300 })
  .png()
  .toBuffer();

await sharp(join(assets, "og.svg"))
  .composite([{ input: logo, left: 100, top: 90 }])
  .png()
  .toFile(join(root, "public", "og.png"));
console.log("og: wrote public/og.png");
