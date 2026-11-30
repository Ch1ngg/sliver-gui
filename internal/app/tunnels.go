package app

import (
	"context"
	"fmt"
	"net"
	"sliver-gui/internal/sliverclient"
	"strings"

	"github.com/bishopfox/sliver/protobuf/clientpb"
	"github.com/bishopfox/sliver/protobuf/commonpb"
	"github.com/bishopfox/sliver/protobuf/sliverpb"
)

// ─── Reverse port forwarding (session) ──────────────────────────────────────────

type RportFwdView struct {
	ID      uint32 `json:"id"`
	Bind    string `json:"bind"`
	Forward string `json:"forward"`
}

// rportJoinHostPort builds the "host:port" string Sliver's rportfwd expects.
// Sliver parses BindAddress/ForwardAddress as full host:port strings and ignores
// the separate numeric BindPort/ForwardPort proto fields (the implant does
// tcpProxy.AddRoute(req.BindAddress, ...) and the official sliver-client leaves
// the numeric fields unset). Sending a bare host + separate port — as this code
// used to — makes the implant try to listen on an address with no port, so the
// forward silently never works (issue #5). An empty host binds to all
// interfaces (":port"), matching the official client.
func rportJoinHostPort(host string, port int) string {
	host = strings.TrimSpace(host)
	if strings.Contains(host, ":") { // caller already supplied host:port — leave it
		return host
	}
	if host == "" {
		return fmt.Sprintf(":%d", port)
	}
	return fmt.Sprintf("%s:%d", host, port)
}

// rportAddrString renders a listener address for display. Sliver returns the
// full host:port in the address string with the numeric port field left at 0,
// so we use the string as-is and only fall back to combining a bare host with a
// nonzero port field (defensive against older/edge server responses). The old
// code always did fmt.Sprintf("%s:%d", addr, port), producing "0.0.0.0:0" — the
// "different output" from issue #5.
func rportAddrString(addr string, port uint32) string {
	addr = strings.TrimSpace(addr)
	if addr == "" {
		if port == 0 {
			return ""
		}
		return fmt.Sprintf(":%d", port)
	}
	if strings.Contains(addr, ":") || port == 0 {
		return addr
	}
	return fmt.Sprintf("%s:%d", addr, port)
}

func (a *App) StartRportFwd(sessionID, bindAddr string, bindPort int, fwdAddr string, fwdPort int) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.StartRportFwdListener(a.ctx, &sliverpb.RportFwdStartListenerReq{
		// Sliver reads these as full host:port strings and ignores BindPort/
		// ForwardPort, so combine them here (matches sliver-client).
		BindAddress:    rportJoinHostPort(bindAddr, bindPort),
		ForwardAddress: rportJoinHostPort(fwdAddr, fwdPort),
		KeepAlive:      -1,
		Request:        &commonpb.Request{SessionID: sessionID},
	})
	return err
}

func (a *App) ListRportFwds(sessionID string) ([]RportFwdView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.GetRportFwdListeners(a.ctx, &sliverpb.RportFwdListenersReq{
		Request: &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return nil, err
	}
	out := make([]RportFwdView, 0, len(resp.Listeners))
	for _, l := range resp.Listeners {
		out = append(out, RportFwdView{
			ID:      l.ID,
			Bind:    rportAddrString(l.BindAddress, l.BindPort),
			Forward: rportAddrString(l.ForwardAddress, l.ForwardPort),
		})
	}
	return out, nil
}

func (a *App) StopRportFwd(sessionID string, id uint32) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.StopRportFwdListener(a.ctx, &sliverpb.RportFwdStopListenerReq{
		ID:      id,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	return err
}

// ─── WireGuard tunneling (session, WG implants) ─────────────────────────────────

func (a *App) WGStartPortForward(sessionID string, localPort int, remoteAddr string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.WGStartPortForward(a.ctx, &sliverpb.WGPortForwardStartReq{
		LocalPort:     int32(localPort),
		RemoteAddress: remoteAddr,
		Request:       &commonpb.Request{SessionID: sessionID},
	})
	return err
}

func (a *App) WGStopPortForward(sessionID string, id int) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.WGStopPortForward(a.ctx, &sliverpb.WGPortForwardStopReq{
		ID:      int32(id),
		Request: &commonpb.Request{SessionID: sessionID},
	})
	return err
}

func (a *App) WGStartSocks(sessionID string, port int) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.WGStartSocks(a.ctx, &sliverpb.WGSocksStartReq{
		Port:    int32(port),
		Request: &commonpb.Request{SessionID: sessionID},
	})
	return err
}

func (a *App) WGStopSocks(sessionID string, id int) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.WGStopSocks(a.ctx, &sliverpb.WGSocksStopReq{
		ID:      int32(id),
		Request: &commonpb.Request{SessionID: sessionID},
	})
	return err
}

// ─── Pivot Listeners (per-session) ─────────────────────────────────────────────

type PivotView struct {
	ID          string `json:"id"`
	Type        string `json:"type"`
	BindAddress string `json:"bindAddress"`
}

func (a *App) ListPivots(sessionID string) ([]PivotView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.PivotSessionListeners(a.ctx, &sliverpb.PivotListenersReq{
		Request: &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return nil, err
	}
	out := make([]PivotView, 0, len(resp.Listeners))
	for _, l := range resp.Listeners {
		out = append(out, PivotView{
			ID:          fmt.Sprintf("%d", l.ID),
			Type:        l.Type.String(),
			BindAddress: l.BindAddress,
		})
	}
	return out, nil
}

// StartPivotListener starts a TCP or named-pipe pivot on the implant.
// pivotType: "tcp" or "pipe". bindAddress e.g. "0.0.0.0:9898" (tcp) or a pipe name.
func (a *App) StartPivotListener(sessionID, pivotType, bindAddress string) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	pt := sliverpb.PivotType_TCP
	if strings.Contains(strings.ToLower(pivotType), "pipe") {
		pt = sliverpb.PivotType_NamedPipe
	}
	_, err = client.RPC.PivotStartListener(a.ctx, &sliverpb.PivotStartListenerReq{
		Type:        pt,
		BindAddress: bindAddress,
		Request:     &commonpb.Request{SessionID: sessionID},
	})
	return err
}

func (a *App) StopPivotListener(sessionID string, pivotID uint32) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	_, err = client.RPC.PivotStopListener(a.ctx, &sliverpb.PivotStopListenerReq{
		ID:      pivotID,
		Request: &commonpb.Request{SessionID: sessionID},
	})
	return err
}

// ─── SOCKS5 Proxy ──────────────────────────────────────────────────────────────
//
// The Sliver implant runs the actual SOCKS5 server; the client side just relays
// raw TCP bytes over a SocksProxy bidi stream. We open one stream per accepted
// local connection with a unique TunnelID, and copy bytes in both directions.

type socksProxyHandle struct {
	localPort int
	cancel    context.CancelFunc
	listener  net.Listener
}

func (a *App) StartSocksProxy(sessionID string, localPort int) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	a.advMu.Lock()
	if _, ok := a.socks[sessionID]; ok {
		a.advMu.Unlock()
		return fmt.Errorf("a SOCKS5 proxy is already running for this session")
	}
	a.advMu.Unlock()

	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", localPort))
	if err != nil {
		return fmt.Errorf("listen on 127.0.0.1:%d: %w", localPort, err)
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.advMu.Lock()
	a.socks[sessionID] = &socksProxyHandle{localPort: localPort, cancel: cancel, listener: ln}
	a.advMu.Unlock()

	go a.runSocks(ctx, client, sessionID, ln)
	return nil
}

func (a *App) StopSocksProxy(sessionID string) error {
	a.advMu.Lock()
	h := a.socks[sessionID]
	delete(a.socks, sessionID)
	a.advMu.Unlock()
	if h == nil {
		return fmt.Errorf("no SOCKS5 proxy running for this session")
	}
	h.listener.Close()
	h.cancel()
	return nil
}

// SocksProxyStatus returns the local port for an active proxy, or 0 if none.
func (a *App) SocksProxyStatus(sessionID string) int {
	a.advMu.Lock()
	defer a.advMu.Unlock()
	if h := a.socks[sessionID]; h != nil {
		return h.localPort
	}
	return 0
}

func (a *App) runSocks(ctx context.Context, client *sliverclient.Client, sessionID string, ln net.Listener) {
	go func() { <-ctx.Done(); ln.Close() }()
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go a.socksHandleConn(ctx, client, sessionID, conn)
	}
}

func (a *App) socksHandleConn(ctx context.Context, client *sliverclient.Client, sessionID string, conn net.Conn) {
	defer conn.Close()
	// Register a socks tunnel with the teamserver first so the server can route
	// this stream's frames to the implant's SOCKS server by TunnelID.
	sk, err := client.RPC.CreateSocks(ctx, &sliverpb.Socks{SessionID: sessionID})
	if err != nil {
		return
	}
	tunnelID := sk.TunnelID
	stream, err := client.RPC.SocksProxy(ctx)
	if err != nil {
		return
	}
	defer func() { _, _ = client.RPC.CloseSocks(ctx, &sliverpb.Socks{TunnelID: tunnelID}) }()
	var seq uint64

	// stream -> local conn
	go func() {
		for {
			data, err := stream.Recv()
			if err != nil {
				conn.Close()
				return
			}
			if len(data.Data) > 0 {
				if _, werr := conn.Write(data.Data); werr != nil {
					return
				}
			}
			if data.CloseConn {
				conn.Close()
				return
			}
		}
	}()

	// local conn -> stream
	buf := make([]byte, 4096)
	for {
		n, rerr := conn.Read(buf)
		if n > 0 {
			if serr := stream.Send(&sliverpb.SocksData{
				TunnelID: tunnelID,
				Data:     append([]byte(nil), buf[:n]...),
				Sequence: seq,
				Request:  &commonpb.Request{SessionID: sessionID},
			}); serr != nil {
				break
			}
			seq++
		}
		if rerr != nil {
			break
		}
	}
	_ = stream.Send(&sliverpb.SocksData{
		TunnelID:  tunnelID,
		CloseConn: true,
		Sequence:  seq,
		Request:   &commonpb.Request{SessionID: sessionID},
	})
	_ = stream.CloseSend()
}

// ─── Port Forwarding ───────────────────────────────────────────────────────────
//
// Same raw-relay pattern as SOCKS5, but over the generic Tunnel API. Each local
// connection creates a tunnel and a TunnelData bidi stream, and we copy bytes.
//
// NOTE: the remote target is sent as the first TunnelData frame so the implant
// knows where to dial. Verify this handshake against your sliver v1.7.3 implant
// on-device — if the implant expects the target elsewhere this is the one spot
// to adjust; the byte-relay loop below is protocol-agnostic.

type portfwdHandle struct {
	localPort int
	remote    string
	cancel    context.CancelFunc
	listener  net.Listener
}

type PortForwardView struct {
	LocalPort int    `json:"localPort"`
	Remote    string `json:"remote"`
}

func (a *App) AddPortForward(sessionID string, localPort int, remoteHost string, remotePort int) error {
	client, err := a.requireClient()
	if err != nil {
		return err
	}
	remote := fmt.Sprintf("%s:%d", remoteHost, remotePort)
	ln, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", localPort))
	if err != nil {
		return fmt.Errorf("listen on 127.0.0.1:%d: %w", localPort, err)
	}
	ctx, cancel := context.WithCancel(a.ctx)
	a.advMu.Lock()
	a.portfwds[sessionID] = append(a.portfwds[sessionID], &portfwdHandle{
		localPort: localPort, remote: remote, cancel: cancel, listener: ln,
	})
	a.advMu.Unlock()

	go a.runPortfwd(ctx, client, sessionID, remote, ln)
	return nil
}

func (a *App) RemovePortForward(sessionID string, localPort int) error {
	a.advMu.Lock()
	defer a.advMu.Unlock()
	list := a.portfwds[sessionID]
	for i, h := range list {
		if h.localPort == localPort {
			h.listener.Close()
			h.cancel()
			a.portfwds[sessionID] = append(list[:i], list[i+1:]...)
			return nil
		}
	}
	return fmt.Errorf("no port forward on local port %d", localPort)
}

func (a *App) ListPortForwards(sessionID string) ([]PortForwardView, error) {
	a.advMu.Lock()
	defer a.advMu.Unlock()
	list := a.portfwds[sessionID]
	out := make([]PortForwardView, 0, len(list))
	for _, h := range list {
		out = append(out, PortForwardView{LocalPort: h.localPort, Remote: h.remote})
	}
	return out, nil
}

func (a *App) runPortfwd(ctx context.Context, client *sliverclient.Client, sessionID, remote string, ln net.Listener) {
	go func() { <-ctx.Done(); ln.Close() }()
	for {
		conn, err := ln.Accept()
		if err != nil {
			return
		}
		go a.portfwdHandleConn(ctx, client, sessionID, remote, conn)
	}
}

func (a *App) portfwdHandleConn(ctx context.Context, client *sliverclient.Client, sessionID, remote string, conn net.Conn) {
	defer conn.Close()
	rpcTunnel, err := client.RPC.CreateTunnel(ctx, &sliverpb.Tunnel{SessionID: sessionID})
	if err != nil {
		return
	}
	tunnelID := rpcTunnel.GetTunnelID()
	stream, err := client.RPC.TunnelData(ctx)
	if err != nil {
		return
	}
	var seq uint64

	// First frame: tell the implant where to dial (see NOTE above).
	_ = stream.Send(&sliverpb.TunnelData{TunnelID: tunnelID, Data: []byte(remote), Sequence: seq})
	seq++

	// stream -> local conn
	go func() {
		for {
			td, err := stream.Recv()
			if err != nil {
				conn.Close()
				return
			}
			if len(td.Data) > 0 {
				if _, werr := conn.Write(td.Data); werr != nil {
					return
				}
			}
			if td.Closed {
				conn.Close()
				return
			}
		}
	}()

	// local conn -> stream
	buf := make([]byte, 4096)
	for {
		n, rerr := conn.Read(buf)
		if n > 0 {
			if serr := stream.Send(&sliverpb.TunnelData{
				TunnelID: tunnelID,
				Data:     append([]byte(nil), buf[:n]...),
				Sequence: seq,
			}); serr != nil {
				break
			}
			seq++
		}
		if rerr != nil {
			break
		}
	}
	_ = stream.Send(&sliverpb.TunnelData{TunnelID: tunnelID, Closed: true, Sequence: seq})
	_ = stream.CloseSend()
	_, _ = client.RPC.CloseTunnel(ctx, &sliverpb.Tunnel{TunnelID: tunnelID, SessionID: sessionID})
}

// ─── WireGuard tunnel status ────────────────────────────────────────────────

// WGForwarderView is one active WireGuard TCP forwarder.
type WGForwarderView struct {
	ID         int32  `json:"id"`
	LocalAddr  string `json:"localAddr"`
	RemoteAddr string `json:"remoteAddr"`
}

// ListWGForwarders lists active WireGuard TCP forwarders on a session.
func (a *App) ListWGForwarders(sessionID string) ([]WGForwarderView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.WGListForwarders(a.ctx, &sliverpb.WGTCPForwardersReq{
		Request: &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return nil, err
	}
	out := make([]WGForwarderView, 0, len(resp.Forwarders))
	for _, f := range resp.Forwarders {
		out = append(out, WGForwarderView{ID: f.ID, LocalAddr: f.LocalAddr, RemoteAddr: f.RemoteAddr})
	}
	return out, nil
}

// WGSocksView is one active WireGuard SOCKS server.
type WGSocksView struct {
	ID        int32  `json:"id"`
	LocalAddr string `json:"localAddr"`
}

// ListWGSocks lists active WireGuard SOCKS servers on a session.
func (a *App) ListWGSocks(sessionID string) ([]WGSocksView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.WGListSocksServers(a.ctx, &sliverpb.WGSocksServersReq{
		Request: &commonpb.Request{SessionID: sessionID},
	})
	if err != nil {
		return nil, err
	}
	out := make([]WGSocksView, 0, len(resp.Servers))
	for _, s := range resp.Servers {
		out = append(out, WGSocksView{ID: s.ID, LocalAddr: s.LocalAddr})
	}
	return out, nil
}

// ─── Pivot graph ────────────────────────────────────────────────────────────

// PivotNodeView is a node in the pivot graph (peer topology).
type PivotNodeView struct {
	PeerID    int64           `json:"peerId"`
	SessionID string          `json:"sessionId"`
	Name      string          `json:"name"`
	Hostname  string          `json:"hostname"`
	Children  []PivotNodeView `json:"children"`
}

func pivotNode(e *clientpb.PivotGraphEntry) PivotNodeView {
	n := PivotNodeView{PeerID: e.PeerID, Name: e.Name}
	if e.Session != nil {
		n.Hostname = e.Session.Hostname
		n.SessionID = e.Session.ID
	}
	for _, c := range e.Children {
		n.Children = append(n.Children, pivotNode(c))
	}
	return n
}

// GetPivotGraph returns the current pivot (peer-to-peer) topology.
func (a *App) GetPivotGraph() ([]PivotNodeView, error) {
	client, err := a.requireClient()
	if err != nil {
		return nil, err
	}
	resp, err := client.RPC.PivotGraph(a.ctx, &commonpb.Empty{})
	if err != nil {
		return nil, err
	}
	out := make([]PivotNodeView, 0, len(resp.Children))
	for _, e := range resp.Children {
		out = append(out, pivotNode(e))
	}
	return out, nil
}
