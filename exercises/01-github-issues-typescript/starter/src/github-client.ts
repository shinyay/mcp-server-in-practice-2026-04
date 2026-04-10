export class GitHubClient {
  private baseUrl = "https://api.github.com";
  private headers: Record<string, string>;

  constructor(token: string) {
    this.headers = {
      Authorization: `Bearer ${token}`,
      Accept: "application/vnd.github.v3+json",
      "User-Agent": "mcp-workshop",
    };
  }

  async listIssues(owner: string, repo: string, state = "open", perPage = 10): Promise<any[]> {
    const url = `${this.baseUrl}/repos/${owner}/${repo}/issues?state=${state}&per_page=${perPage}`;
    const res = await fetch(url, { headers: this.headers });
    if (!res.ok) throw new Error(`GitHub API error: ${res.status} ${res.statusText}`);
    return res.json();
  }

  async getIssue(owner: string, repo: string, issueNumber: number): Promise<any> {
    const url = `${this.baseUrl}/repos/${owner}/${repo}/issues/${issueNumber}`;
    const res = await fetch(url, { headers: this.headers });
    if (!res.ok) throw new Error(`GitHub API error: ${res.status} ${res.statusText}`);
    return res.json();
  }

  async createIssue(owner: string, repo: string, title: string, body = "", labels: string[] = []): Promise<any> {
    const url = `${this.baseUrl}/repos/${owner}/${repo}/issues`;
    const res = await fetch(url, {
      method: "POST",
      headers: { ...this.headers, "Content-Type": "application/json" },
      body: JSON.stringify({ title, body, labels }),
    });
    if (!res.ok) throw new Error(`GitHub API error: ${res.status} ${res.statusText}`);
    return res.json();
  }

  async searchIssues(query: string): Promise<any> {
    const url = `${this.baseUrl}/search/issues?q=${encodeURIComponent(query)}`;
    const res = await fetch(url, { headers: this.headers });
    if (!res.ok) throw new Error(`GitHub API error: ${res.status} ${res.statusText}`);
    return res.json();
  }

  async getRepo(owner: string, repo: string): Promise<any> {
    const url = `${this.baseUrl}/repos/${owner}/${repo}`;
    const res = await fetch(url, { headers: this.headers });
    if (!res.ok) throw new Error(`GitHub API error: ${res.status} ${res.statusText}`);
    return res.json();
  }

  async listLabels(owner: string, repo: string): Promise<any[]> {
    const url = `${this.baseUrl}/repos/${owner}/${repo}/labels`;
    const res = await fetch(url, { headers: this.headers });
    if (!res.ok) throw new Error(`GitHub API error: ${res.status} ${res.statusText}`);
    return res.json();
  }
}
