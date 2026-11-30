package app

import (
	"net/http"
	"os"
	"path/filepath"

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
