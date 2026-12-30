//go:build linux
// +build linux

package ingress

import (
	"fmt"
	"net"
	"unsafe"

	"golang.org/x/sys/unix"
)

func getOriginalDst(conn *net.TCPConn) (*net.TCPAddr, error) {
	// 不能用 conn.File().Fd()：它会清掉 O_NONBLOCK，而复制出的描述符与原连接共享这个标志，
	// 之后 conn 的每次读都会占住一个系统线程，SetReadDeadline 也不再生效。
	rawConn, err := conn.SyscallConn()
	if err != nil {
		return nil, fmt.Errorf("failed to get raw connection: %w", err)
	}

	const soOriginalDst = 80

	var addr unix.RawSockaddrInet4
	addrLen := uint32(unsafe.Sizeof(addr))

	var errno unix.Errno
	if err := rawConn.Control(func(fd uintptr) {
		_, _, errno = unix.Syscall6(
			unix.SYS_GETSOCKOPT,
			fd,
			uintptr(unix.SOL_IP),
			uintptr(soOriginalDst),
			uintptr(unsafe.Pointer(&addr)),
			uintptr(unsafe.Pointer(&addrLen)),
			0,
		)
	}); err != nil {
		return nil, fmt.Errorf("failed to access raw connection: %w", err)
	}
	if errno != 0 {
		return nil, fmt.Errorf("getsockopt SO_ORIGINAL_DST failed: %v", errno)
	}

	ip := net.IPv4(addr.Addr[0], addr.Addr[1], addr.Addr[2], addr.Addr[3])
	port := int(addr.Port>>8 | addr.Port<<8)
	return &net.TCPAddr{IP: ip, Port: port}, nil
}
