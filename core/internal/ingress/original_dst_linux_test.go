package ingress

import (
	"net"
	"testing"

	"golang.org/x/sys/unix"
)

// 读取原始目标不能改变连接的非阻塞模式，否则读超时失效，每条连接还会占住一个系统线程。
func TestGetOriginalDstKeepsConnNonblocking(t *testing.T) {
	listener, err := net.ListenTCP("tcp4", &net.TCPAddr{IP: net.IPv4(127, 0, 0, 1)})
	if err != nil {
		t.Fatalf("listen: %v", err)
	}
	defer listener.Close()

	peer, err := net.DialTCP("tcp4", nil, listener.Addr().(*net.TCPAddr))
	if err != nil {
		t.Fatalf("dial: %v", err)
	}
	defer peer.Close()

	conn, err := listener.AcceptTCP()
	if err != nil {
		t.Fatalf("accept: %v", err)
	}
	defer conn.Close()

	if !isNonblocking(t, conn) {
		t.Fatal("accepted connection is blocking before getOriginalDst")
	}
	// 测试连接没有经过 REDIRECT，查不到原始目标，这里只关心副作用。
	_, _ = getOriginalDst(conn)
	if !isNonblocking(t, conn) {
		t.Fatal("getOriginalDst switched the connection to blocking mode")
	}
}

func isNonblocking(t *testing.T, conn *net.TCPConn) bool {
	t.Helper()
	rawConn, err := conn.SyscallConn()
	if err != nil {
		t.Fatalf("raw connection: %v", err)
	}
	var flags int
	var flagsErr error
	if err := rawConn.Control(func(fd uintptr) {
		flags, flagsErr = unix.FcntlInt(fd, unix.F_GETFL, 0)
	}); err != nil {
		t.Fatalf("access raw connection: %v", err)
	}
	if flagsErr != nil {
		t.Fatalf("F_GETFL: %v", flagsErr)
	}
	return flags&unix.O_NONBLOCK != 0
}
