package app

import (
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
)

// ─── Websites / Canaries (server) ───────────────────────────────────────────────

type WebsiteView struct {
	ID    string `json:"id"`
	Name  string `json:"name"`
	Paths int    `json:"paths"`
}

func (a *App) ListWebsites() ([]WebsiteView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.Websites(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	out := make([]WebsiteView, 0, len(resp.Websites))
	for _, w := range resp.Websites {
		out = append(out, WebsiteView{ID: w.ID, Name: w.Name, Paths: len(w.Contents)})
	}
	return out, nil
}

const maxWebsiteContentSize = 2 << 20

type WebsiteContentView struct {
	Path        string `json:"path"`
	ContentType string `json:"contentType"`
	Size        uint64 `json:"size"`
}

type WebsiteDetail struct {
	ID       string               `json:"id"`
	Name     string               `json:"name"`
	Contents []WebsiteContentView `json:"contents"`
}

func (a *App) website(name string) (*clientpb.Website, error) {
	name = strings.TrimSpace(name)
	if name == "" {
		return nil, fmt.Errorf("website name is required")
	}
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	website, err := client.RPC.Website(a.ctx, &clientpb.Website{Name: name})
	if err != nil {
		return nil, err
	}
	if website == nil {
		return nil, fmt.Errorf("website %s was not found", name)
	}
	return website, nil
}

// GetWebsite returns website and content metadata without returning content
// bytes to the frontend.
func (a *App) GetWebsite(name string) (WebsiteDetail, error) {
	website, err := a.website(name)
	if err != nil {
		return WebsiteDetail{}, err
	}
	detail := WebsiteDetail{
		ID:       website.ID,
		Name:     website.Name,
		Contents: make([]WebsiteContentView, 0, len(website.Contents)),
	}
	for path, content := range website.Contents {
		if content == nil {
			detail.Contents = append(detail.Contents, WebsiteContentView{Path: path})
			continue
		}
		contentPath := content.Path
		if contentPath == "" {
			contentPath = path
		}
		detail.Contents = append(detail.Contents, WebsiteContentView{
			Path:        contentPath,
			ContentType: content.ContentType,
			Size:        content.Size,
		})
	}
	sort.Slice(detail.Contents, func(i, j int) bool {
		return detail.Contents[i].Path < detail.Contents[j].Path
	})
	return detail, nil
}

// ReadWebsiteContent returns one text preview, capped at 2 MiB before decoding.
func (a *App) ReadWebsiteContent(name, path string) (string, error) {
	if path == "" {
		return "", fmt.Errorf("website content path is required")
	}
	website, err := a.website(name)
	if err != nil {
		return "", err
	}
	content := website.Contents[path]
	if content == nil {
		return "", fmt.Errorf("website content %s was not found", path)
	}
	if content.Size > maxWebsiteContentSize || len(content.Content) > maxWebsiteContentSize {
		return "", fmt.Errorf("website content exceeds the 2 MiB preview limit")
	}
	return decodeText(content.Content), nil
}

// CreateWebsite creates a hosted website by adding its initial index page.
func (a *App) CreateWebsite(name, html string) error {
	name = strings.TrimSpace(name)
	if name == "" {
		return fmt.Errorf("website name is required")
	}
	if html == "" {
		return fmt.Errorf("initial website content is required")
	}
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	inventory, err := client.RPC.Websites(a.ctx, &commonpb.Empty{})
	if err != nil {
		return err
	}
	for _, website := range inventory.GetWebsites() {
		if website.GetName() == name {
			return fmt.Errorf("website %s already exists", name)
		}
	}
	data := []byte(html)
	const path = "/index.html"
	a.audit.log("website-create", name, path)
	_, err = client.RPC.WebsiteAddContent(a.ctx, &clientpb.WebsiteAddContent{
		Name: name,
		Contents: map[string]*clientpb.WebContent{
			path: {Path: path, ContentType: http.DetectContentType(data), Content: data, Size: uint64(len(data))},
		},
	})
	return err
}

func (a *App) RemoveWebsite(name string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.WebsiteRemove(a.ctx, &clientpb.Website{Name: name})
	return err
}

type CanaryView struct {
	Domain      string `json:"domain"`
	ImplantName string `json:"implantName"`
	Triggered   bool   `json:"triggered"`
	Count       uint32 `json:"count"`
	Latest      string `json:"latest"`
}

func (a *App) ListCanaries() ([]CanaryView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.Canaries(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	out := make([]CanaryView, 0, len(resp.Canaries))
	for _, c := range resp.Canaries {
		out = append(out, CanaryView{Domain: c.Domain, ImplantName: c.ImplantName, Triggered: c.Triggered, Count: c.Count, Latest: c.LatestTrigger})
	}
	return out, nil
}

// ─── Website content management ─────────────────────────────────────────────

// AddWebsiteContent uploads a local file to a hosted website at the given path.
func (a *App) AddWebsiteContent(website, webPath, localFile string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(localFile)
	if err != nil {
		return err
	}
	ctype := http.DetectContentType(data)
	if webPath == "" {
		webPath = "/" + filepath.Base(localFile)
	}
	a.audit.log("website-add", website, webPath+" <- "+localFile)
	_, err = client.RPC.WebsiteAddContent(a.ctx, &clientpb.WebsiteAddContent{
		Name: website,
		Contents: map[string]*clientpb.WebContent{
			webPath: {Path: webPath, ContentType: ctype, Content: data, Size: uint64(len(data))},
		},
	})
	return err
}

// RemoveWebsiteContent removes a path from a hosted website.
func (a *App) RemoveWebsiteContent(website, webPath string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	a.audit.log("website-rm", website, webPath)
	_, err = client.RPC.WebsiteRemoveContent(a.ctx, &clientpb.WebsiteRemoveContent{
		Name:  website,
		Paths: []string{webPath},
	})
	return err
}

// ─── Website content update ─────────────────────────────────────────────────

// UpdateWebsiteContent replaces the file served at a website path.
func (a *App) UpdateWebsiteContent(website, webPath, localFile string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	data, err := os.ReadFile(localFile)
	if err != nil {
		return err
	}
	if webPath == "" {
		webPath = "/" + filepath.Base(localFile)
	}
	a.audit.log("website-update", website, webPath)
	_, err = client.RPC.WebsiteUpdateContent(a.ctx, &clientpb.WebsiteAddContent{
		Name: website,
		Contents: map[string]*clientpb.WebContent{
			webPath: {Path: webPath, ContentType: http.DetectContentType(data), Content: data, Size: uint64(len(data))},
		},
	})
	return err
}
