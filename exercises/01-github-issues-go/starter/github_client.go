package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
)

type GitHubClient struct {
	token   string
	baseURL string
	client  *http.Client
}

func NewGitHubClient(token string) *GitHubClient {
	return &GitHubClient{
		token:   token,
		baseURL: "https://api.github.com",
		client:  &http.Client{},
	}
}

func (g *GitHubClient) doRequest(method, path string, body io.Reader) ([]byte, error) {
	req, err := http.NewRequest(method, g.baseURL+path, body)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+g.token)
	req.Header.Set("Accept", "application/vnd.github.v3+json")
	req.Header.Set("User-Agent", "mcp-workshop")
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := g.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}
	if resp.StatusCode >= 400 {
		return nil, fmt.Errorf("GitHub API error %d: %s", resp.StatusCode, string(data))
	}
	return data, nil
}

func (g *GitHubClient) ListIssues(owner, repo, state string, perPage int) ([]map[string]interface{}, error) {
	path := fmt.Sprintf("/repos/%s/%s/issues?state=%s&per_page=%d", owner, repo, state, perPage)
	data, err := g.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var issues []map[string]interface{}
	return issues, json.Unmarshal(data, &issues)
}

func (g *GitHubClient) GetIssue(owner, repo string, number int) (map[string]interface{}, error) {
	path := fmt.Sprintf("/repos/%s/%s/issues/%d", owner, repo, number)
	data, err := g.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var issue map[string]interface{}
	return issue, json.Unmarshal(data, &issue)
}

func (g *GitHubClient) CreateIssue(owner, repo, title, body string, labels []string) (map[string]interface{}, error) {
	payload := map[string]interface{}{"title": title, "body": body}
	if len(labels) > 0 {
		payload["labels"] = labels
	}
	jsonBody, _ := json.Marshal(payload)
	path := fmt.Sprintf("/repos/%s/%s/issues", owner, repo)
	data, err := g.doRequest("POST", path, strings.NewReader(string(jsonBody)))
	if err != nil {
		return nil, err
	}
	var issue map[string]interface{}
	return issue, json.Unmarshal(data, &issue)
}

func (g *GitHubClient) SearchIssues(query string) (map[string]interface{}, error) {
	path := fmt.Sprintf("/search/issues?q=%s", url.QueryEscape(query))
	data, err := g.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var result map[string]interface{}
	return result, json.Unmarshal(data, &result)
}

func (g *GitHubClient) GetRepo(owner, repo string) (map[string]interface{}, error) {
	path := fmt.Sprintf("/repos/%s/%s", owner, repo)
	data, err := g.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var r map[string]interface{}
	return r, json.Unmarshal(data, &r)
}

func (g *GitHubClient) ListLabels(owner, repo string) ([]map[string]interface{}, error) {
	path := fmt.Sprintf("/repos/%s/%s/labels", owner, repo)
	data, err := g.doRequest("GET", path, nil)
	if err != nil {
		return nil, err
	}
	var labels []map[string]interface{}
	return labels, json.Unmarshal(data, &labels)
}
