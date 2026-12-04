/*
 * Copyright (c) 2026 Gilles DUBOIS
 *
 * Permission to use, copy, modify, and distribute this software for any
 * purpose with or without fee is hereby granted, provided that the above
 * copyright notice and this permission notice appear in all copies.
 *
 * THE SOFTWARE IS PROVIDED "AS IS" AND THE AUTHOR DISCLAIMS ALL WARRANTIES
 * WITH REGARD TO THIS SOFTWARE INCLUDING ALL IMPLIED WARRANTIES OF
 * MERCHANTABILITY AND FITNESS. IN NO EVENT SHALL THE AUTHOR BE LIABLE FOR
 * ANY SPECIAL, DIRECT, INDIRECT, OR CONSEQUENTIAL DAMAGES OR ANY DAMAGES
 * WHATSOEVER RESULTING FROM LOSS OF USE, DATA OR PROFITS, WHETHER IN AN
 * ACTION OF CONTRACT, NEGLIGENCE OR OTHER TORTIOUS ACTION, ARISING OUT OF
 * OR IN CONNECTION WITH THE USE OR PERFORMANCE OF THIS SOFTWARE.
 */

package proxmox

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"time"
)

const resourceCacheTTL = 15 * time.Second

type vmResource struct {
	VMID   int    `json:"vmid"`
	Type   string `json:"type"`
	Node   string `json:"node"`
	Name   string `json:"name,omitempty"`
	Pool   string `json:"pool,omitempty"`
	Status string `json:"status,omitempty"`
}

type poolResponse struct {
	PoolID string `json:"poolid"`
}

func (c *Client) VMType(ctx context.Context, vmid int) (string, error) {
	res, err := c.vmResourceByID(ctx, vmid)
	if err != nil {
		return "", err
	}
	return res.Type, nil
}

func (c *Client) VMPool(ctx context.Context, vmid int) (string, error) {
	res, err := c.vmResourceByID(ctx, vmid)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(res.Pool), nil
}

func (c *Client) PoolExists(ctx context.Context, pool string) (bool, error) {
	pool = strings.TrimSpace(pool)
	if pool == "" {
		return false, nil
	}

	stdout, err := c.runPvesh(ctx, "pvesh get pools failed", "get", "/pools", "--output-format", "json")
	if err != nil {
		return false, err
	}
	var pools []poolResponse
	if err := json.Unmarshal([]byte(stdout), &pools); err != nil {
		return false, fmt.Errorf("failed to parse pools: %w", err)
	}
	for _, p := range pools {
		if p.PoolID == pool {
			return true, nil
		}
	}
	return false, nil
}

func (c *Client) vmResourceByID(ctx context.Context, vmid int) (vmResource, error) {
	resources, err := c.listResources(ctx)
	if err != nil {
		return vmResource{}, err
	}

	for _, res := range resources {
		if res.VMID != vmid || (res.Type != "qemu" && res.Type != "lxc") {
			continue
		}
		if c.cfg.Node != "" && res.Node != c.cfg.Node {
			return vmResource{}, fmt.Errorf("%s %d runs on node %s, not on %s: back it up from that node", res.Type, vmid, res.Node, c.cfg.Node)
		}
		return res, nil
	}

	return vmResource{}, fmt.Errorf("unable to determine VM resource for vmid %d", vmid)
}

func (c *Client) listResources(ctx context.Context) ([]vmResource, error) {
	if cached, ok := c.cachedResources(); ok {
		return cached, nil
	}

	stdout, err := c.runPvesh(ctx, "pvesh get cluster resources failed", "get", "/cluster/resources", "--type", "vm", "--output-format", "json")
	if err != nil {
		return nil, err
	}

	var resources []vmResource
	if err := json.Unmarshal([]byte(stdout), &resources); err != nil {
		return nil, fmt.Errorf("failed to parse cluster resources: %w", err)
	}

	c.setResourceCache(resources)
	return resources, nil
}

func (c *Client) cachedResources() ([]vmResource, bool) {
	c.resourceCacheMu.Lock()
	defer c.resourceCacheMu.Unlock()

	if len(c.resourceCache) == 0 {
		return nil, false
	}
	if time.Since(c.resourceCacheAt) > resourceCacheTTL {
		return nil, false
	}
	cached := make([]vmResource, len(c.resourceCache))
	copy(cached, c.resourceCache)
	return cached, true
}

func (c *Client) setResourceCache(resources []vmResource) {
	c.resourceCacheMu.Lock()
	c.resourceCache = append([]vmResource(nil), resources...)
	c.resourceCacheAt = time.Now()
	c.resourceCacheMu.Unlock()
}
