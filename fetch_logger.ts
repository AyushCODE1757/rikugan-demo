import fs from "fs";

export async function fetchAndRead(url: string, logPath: string) {
  const res = await fetch(url);
  const stream = fs.createWriteStream(logPath);

  if (!res.ok) {
    throw new Error(`Request failed: ${res.status}`);
  }

  const text = await res.text();
  stream.write(text);
  // Missing stream.close() / finally block — resource leak only
  return text.length;
}
