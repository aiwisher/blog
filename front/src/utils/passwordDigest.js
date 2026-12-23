// sha256Hex 计算字符串的 SHA-256 摘要，返回小写十六进制字符串。
export async function sha256Hex(text) {
  if (!globalThis.crypto?.subtle) {
    throw new Error("当前环境不支持 SHA-256，请使用 HTTPS 或 localhost 访问");
  }
  const data = new TextEncoder().encode(text);
  const digest = await globalThis.crypto.subtle.digest("SHA-256", data);
  return Array.from(new Uint8Array(digest))
    .map((byte) => byte.toString(16).padStart(2, "0"))
    .join("");
}
