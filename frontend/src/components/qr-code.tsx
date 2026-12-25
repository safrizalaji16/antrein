import qrcode from "qrcode-generator";

/** Renders text as a crisp SVG QR code with the four-module quiet zone. */
export function QrCode({ value, label, className }: Readonly<{ value: string; label: string; className?: string }>) {
  const code = qrcode(0, "M");
  code.addData(value);
  code.make();
  const count = code.getModuleCount();
  let path = "";
  for (let row = 0; row < count; row += 1) {
    for (let column = 0; column < count; column += 1) {
      if (code.isDark(row, column)) path += `M${column + 4} ${row + 4}h1v1h-1z`;
    }
  }
  const size = count + 8;
  return (
    <svg aria-label={label} className={className} role="img" shapeRendering="crispEdges" viewBox={`0 0 ${size} ${size}`}>
      <rect fill="#fff" height={size} width={size} />
      <path d={path} fill="#16214a" />
    </svg>
  );
}
