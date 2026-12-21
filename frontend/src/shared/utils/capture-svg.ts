// Draws the chart SVGs inside an element to a PNG, so a reading can keep the chart as it was at that moment.

/** Properties copied from the live style: a standalone SVG image cannot see the page's CSS or its variables. */
const STYLE_PROPS = [
  'fill',
  'fill-opacity',
  'stroke',
  'stroke-width',
  'stroke-opacity',
  'stroke-dasharray',
  'stroke-linecap',
  'stroke-linejoin',
  'opacity',
  'font-family',
  'font-size',
  'font-weight',
  'text-anchor',
  'dominant-baseline',
  'visibility',
  'display',
];

const MAX_BYTES = 1 << 20; // the server's limit for one picture
const WIDTHS = [1200, 800]; // the second try keeps a busy chart under the limit

function inlineStyles(src: Element, dst: Element): void {
  const cs = getComputedStyle(src);
  const style = (dst as SVGElement).style;
  for (const p of STYLE_PROPS) style.setProperty(p, cs.getPropertyValue(p));
  for (let i = 0; i < src.children.length; i++) inlineStyles(src.children[i], dst.children[i]);
}

/** The first opaque background up the tree, so the picture has the surface colour the user saw. */
function surfaceColor(el: Element | null): string {
  for (; el; el = el.parentElement) {
    const c = getComputedStyle(el).backgroundColor;
    if (c && c !== 'transparent' && !/rgba\(.*,\s*0\)$/.test(c)) return c;
  }
  return '#ffffff';
}

interface Layer {
  url: string;
  w: number;
  h: number;
}

function load(url: string): Promise<HTMLImageElement> {
  return new Promise((resolve, reject) => {
    const img = new Image();
    img.onload = () => resolve(img);
    img.onerror = () => reject(new Error('svg image failed'));
    img.src = url;
  });
}

/**
 * Stacks the chart SVGs (price, RSI, MACD: the ones with role="img") under `root` into one PNG about 1200 px
 * wide. The SVGs are cloned and styled before the first await, so the picture is the chart at the call.
 * Returns null when there is nothing to draw or the browser cannot: a missing picture never blocks anything.
 */
export async function captureChartPng(root: Element | null): Promise<Blob | null> {
  try {
    if (!root) return null;
    const layers: Layer[] = [];
    for (const svg of Array.from(root.querySelectorAll<SVGSVGElement>('svg[role="img"]'))) {
      const { width, height } = svg.getBoundingClientRect();
      if (width < 1 || height < 1) continue;
      const clone = svg.cloneNode(true) as SVGSVGElement;
      inlineStyles(svg, clone);
      clone.setAttribute('xmlns', 'http://www.w3.org/2000/svg');
      clone.setAttribute('width', String(width));
      clone.setAttribute('height', String(height));
      clone.removeAttribute('tabindex');
      const xml = new XMLSerializer().serializeToString(clone);
      layers.push({
        url: `data:image/svg+xml;charset=utf-8,${encodeURIComponent(xml)}`,
        w: width,
        h: height,
      });
    }
    if (layers.length === 0) return null;
    const background = surfaceColor(root);
    const images = await Promise.all(layers.map((l) => load(l.url)));

    const gap = 8;
    const natural = Math.max(...layers.map((l) => l.w));
    for (const target of WIDTHS) {
      const k = target / natural;
      const canvas = document.createElement('canvas');
      canvas.width = Math.round(target);
      canvas.height = Math.round(layers.reduce((s, l) => s + l.h * k + gap * k, -gap * k));
      const ctx = canvas.getContext('2d');
      if (!ctx) return null;
      ctx.fillStyle = background;
      ctx.fillRect(0, 0, canvas.width, canvas.height);
      let y = 0;
      layers.forEach((l, i) => {
        ctx.drawImage(images[i], 0, y, l.w * k, l.h * k);
        y += (l.h + gap) * k;
      });
      const blob = await new Promise<Blob | null>((resolve) => canvas.toBlob(resolve, 'image/png'));
      if (blob && blob.size <= MAX_BYTES) return blob;
    }
    return null;
  } catch {
    return null;
  }
}
