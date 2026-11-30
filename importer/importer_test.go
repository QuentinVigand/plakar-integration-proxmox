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

package importer

import "testing"

func TestParseVMID(t *testing.T) {
	for _, tc := range []struct {
		config  map[string]string
		want    int
		wantErr bool
	}{
		{map[string]string{"vmid": "101"}, 101, false},
		{map[string]string{}, 0, true},
		{map[string]string{"vmid": ""}, 0, true},
		{map[string]string{"vmid": "abc"}, 0, true},
		{map[string]string{"vmid": "0"}, 0, true},
		{map[string]string{"pool": "prod"}, 0, true},
		{map[string]string{"all": "true"}, 0, true},
		{map[string]string{"vmid": "101", "pool": "prod"}, 0, true},
	} {
		got, err := parseVMID(tc.config)
		if (err != nil) != tc.wantErr || got != tc.want {
			t.Errorf("%v: got %d, %v", tc.config, got, err)
		}
	}
}
