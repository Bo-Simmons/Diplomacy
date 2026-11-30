export const api = import.meta.env.VITE_API_BASE_URL ?? "http://localhost:8080";
export const adminHeaders = { "X-Local-Admin": "1" };

export async function read<T>(path: string, headers: Record<string, string>, signal?: AbortSignal): Promise<T> {
  const response = await fetch(api + path, { headers, signal });
  if (!response.ok) throw new Error(await response.text());
  return response.json();
}
