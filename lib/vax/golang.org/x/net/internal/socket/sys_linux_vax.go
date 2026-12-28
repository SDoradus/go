// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package socket

const (
	sysRECVMMSG = 0x1a1 // recvmmsg_time64; no timeout is passed
	sysSENDMMSG = 0x10d
)
