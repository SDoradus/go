// Copyright 2026 The Go Authors. All rights reserved.
// Use of this source code is governed by a BSD-style
// license that can be found in the LICENSE file.

package syscall

import "unsafe"

// Linux on the VAX is a new 32-bit port. It has the generic system calls, and
// only those with 64-bit times. Timespec has 64-bit fields for that reason;
// Timeval has 32-bit fields because Rusage and some socket options do.

const (
	_SYS_setgroups  = SYS_SETGROUPS
	_SYS_clone3     = 435
	_SYS_faccessat2 = 439
	_SYS_fchmodat2  = 452

	// The usual names, for the rest of the package and for programs that
	// make system calls themselves. Timespec is what these calls take.
	SYS_CLOCK_ADJTIME         = SYS_CLOCK_ADJTIME64
	SYS_CLOCK_GETRES          = SYS_CLOCK_GETRES_TIME64
	SYS_CLOCK_GETTIME         = SYS_CLOCK_GETTIME64
	SYS_CLOCK_NANOSLEEP       = SYS_CLOCK_NANOSLEEP_TIME64
	SYS_CLOCK_SETTIME         = SYS_CLOCK_SETTIME64
	SYS_FCNTL                 = SYS_FCNTL64
	SYS_FUTEX                 = SYS_FUTEX_TIME64
	SYS_IO_PGETEVENTS         = SYS_IO_PGETEVENTS_TIME64
	SYS_MQ_TIMEDRECEIVE       = SYS_MQ_TIMEDRECEIVE_TIME64
	SYS_MQ_TIMEDSEND          = SYS_MQ_TIMEDSEND_TIME64
	SYS_PPOLL                 = SYS_PPOLL_TIME64
	SYS_PSELECT6              = SYS_PSELECT6_TIME64
	SYS_RECVMMSG              = SYS_RECVMMSG_TIME64
	SYS_RT_SIGTIMEDWAIT       = SYS_RT_SIGTIMEDWAIT_TIME64
	SYS_SCHED_RR_GET_INTERVAL = SYS_SCHED_RR_GET_INTERVAL_TIME64
	SYS_SEMTIMEDOP            = SYS_SEMTIMEDOP_TIME64
	SYS_SENDFILE              = SYS_SENDFILE64
	SYS_TIMERFD_GETTIME       = SYS_TIMERFD_GETTIME64
	SYS_TIMERFD_SETTIME       = SYS_TIMERFD_SETTIME64
	SYS_TIMER_GETTIME         = SYS_TIMER_GETTIME64
	SYS_TIMER_SETTIME         = SYS_TIMER_SETTIME64
	SYS_UTIMENSAT             = SYS_UTIMENSAT_TIME64
)

//sys	EpollWait(epfd int, events []EpollEvent, msec int) (n int, err error) = SYS_EPOLL_PWAIT
//sys	Fchown(fd int, uid int, gid int) (err error)
//sys	Ftruncate(fd int, length int64) (err error) = SYS_FTRUNCATE64
//sysnb	Getegid() (egid int)
//sysnb	Geteuid() (euid int)
//sysnb	Getgid() (gid int)
//sysnb	Getuid() (uid int)
//sys	Listen(s int, n int) (err error)
//sys	pread(fd int, p []byte, offset int64) (n int, err error) = SYS_PREAD64
//sys	pwrite(fd int, p []byte, offset int64) (n int, err error) = SYS_PWRITE64
//sys	Renameat(olddirfd int, oldpath string, newdirfd int, newpath string) (err error) = SYS_RENAMEAT2
//sys	sendfile(outfd int, infd int, offset *int64, count int) (written int, err error) = SYS_SENDFILE64
//sys	Setfsgid(gid int) (err error)
//sys	Setfsuid(uid int) (err error)
//sys	Shutdown(fd int, how int) (err error)
//sys	Splice(rfd int, roff *int64, wfd int, woff *int64, len int, flags int) (n int, err error)
//sys	statx(dirfd int, path string, flags int, mask int, stat *statx_t) (err error)

// makedev makes C dev_t from major and minor numbers the glibc way:
// 0xMMMM_MMMM 0xmmmm_mmmm -> 0xMMMM_Mmmm_mmmM_MMmm
func makedev(major uint32, minor uint32) uint64 {
	majorH := uint64(major >> 12)
	majorL := uint64(major & 0xfff)
	minorH := uint64(minor >> 8)
	minorL := uint64(minor & 0xff)
	return (majorH << 44) | (minorH << 20) | (majorL << 8) | minorL
}

func timespecFromStatxTimestamp(x statxTimestamp) Timespec {
	return Timespec{
		Sec:  x.Sec,
		Nsec: int64(x.Nsec),
	}
}

func fstatat(dirfd int, path string, stat *Stat_t, flags int) (err error) {
	var r statx_t
	// Do it the glibc way, add AT_NO_AUTOMOUNT.
	if err = statx(dirfd, path, _AT_NO_AUTOMOUNT|flags, _STATX_BASIC_STATS, &r); err != nil {
		return err
	}

	stat.Dev = makedev(r.Dev_major, r.Dev_minor)
	stat.Ino = r.Ino
	stat.Mode = uint32(r.Mode)
	stat.Nlink = r.Nlink
	stat.Uid = r.Uid
	stat.Gid = r.Gid
	stat.Rdev = makedev(r.Rdev_major, r.Rdev_minor)
	// hope we don't get to process files so large to overflow these size
	// fields...
	stat.Size = int64(r.Size)
	stat.Blksize = int32(r.Blksize)
	stat.Blocks = int64(r.Blocks)
	stat.Atim = timespecFromStatxTimestamp(r.Atime)
	stat.Mtim = timespecFromStatxTimestamp(r.Mtime)
	stat.Ctim = timespecFromStatxTimestamp(r.Ctime)

	return nil
}

func Fstatat(fd int, path string, stat *Stat_t, flags int) (err error) {
	return fstatat(fd, path, stat, flags)
}

func Fstat(fd int, stat *Stat_t) (err error) {
	return fstatat(fd, "", stat, _AT_EMPTY_PATH)
}

func Stat(path string, stat *Stat_t) (err error) {
	return fstatat(_AT_FDCWD, path, stat, 0)
}

func Lchown(path string, uid int, gid int) (err error) {
	return Fchownat(_AT_FDCWD, path, uid, gid, _AT_SYMLINK_NOFOLLOW)
}

func Lstat(path string, stat *Stat_t) (err error) {
	return fstatat(_AT_FDCWD, path, stat, _AT_SYMLINK_NOFOLLOW)
}

//sys	SyncFileRange(fd int, off int64, n int64, flags int) (err error)
//sys	Truncate(path string, length int64) (err error) = SYS_TRUNCATE64
//sys	accept4(s int, rsa *RawSockaddrAny, addrlen *_Socklen, flags int) (fd int, err error)
//sys	bind(s int, addr unsafe.Pointer, addrlen _Socklen) (err error)
//sys	connect(s int, addr unsafe.Pointer, addrlen _Socklen) (err error)
//sysnb	getgroups(n int, list *_Gid_t) (nn int, err error)
//sys	getsockopt(s int, level int, name int, val unsafe.Pointer, vallen *_Socklen) (err error)
//sys	setsockopt(s int, level int, name int, val unsafe.Pointer, vallen uintptr) (err error)
//sysnb	socket(domain int, typ int, proto int) (fd int, err error)
//sysnb	socketpair(domain int, typ int, proto int, fd *[2]int32) (err error)
//sysnb	getpeername(fd int, rsa *RawSockaddrAny, addrlen *_Socklen) (err error)
//sysnb	getsockname(fd int, rsa *RawSockaddrAny, addrlen *_Socklen) (err error)
//sys	recvfrom(fd int, p []byte, flags int, from *RawSockaddrAny, fromlen *_Socklen) (n int, err error)
//sys	sendto(s int, buf []byte, flags int, to unsafe.Pointer, addrlen _Socklen) (err error)
//sys	recvmsg(s int, msg *Msghdr, flags int) (n int, err error)
//sys	sendmsg(s int, msg *Msghdr, flags int) (n int, err error)
//sys	mmap2(addr uintptr, length uintptr, prot int, flags int, fd int, pageOffset uintptr) (xaddr uintptr, err error)

func mmap(addr uintptr, length uintptr, prot int, flags int, fd int, offset int64) (xaddr uintptr, err error) {
	page := uintptr(offset / 4096)
	if offset != int64(page)*4096 {
		return 0, EINVAL
	}
	return mmap2(addr, length, prot, flags, fd, page)
}

func Fstatfs(fd int, buf *Statfs_t) (err error) {
	_, _, e := Syscall(SYS_FSTATFS64, uintptr(fd), unsafe.Sizeof(*buf), uintptr(unsafe.Pointer(buf)))
	if e != 0 {
		err = errnoErr(e)
	}
	return
}

func Statfs(path string, buf *Statfs_t) (err error) {
	p, err := BytePtrFromString(path)
	if err != nil {
		return err
	}
	_, _, e := Syscall(SYS_STATFS64, uintptr(unsafe.Pointer(p)), unsafe.Sizeof(*buf), uintptr(unsafe.Pointer(buf)))
	if e != 0 {
		err = errnoErr(e)
	}
	return
}

// Underlying system call writes to newoffset via pointer.
// Implemented in assembly to avoid allocation.
func seek(fd int, offset int64, whence int) (newoffset int64, err Errno)

func Seek(fd int, offset int64, whence int) (newoffset int64, err error) {
	newoffset, errno := seek(fd, offset, whence)
	if errno != 0 {
		return 0, errnoErr(errno)
	}
	return newoffset, nil
}

type sigset_t struct {
	X__val [2]uint32
}

//sys	pselect(nfd int, r *FdSet, w *FdSet, e *FdSet, timeout *Timespec, sigmask *sigset_t) (n int, err error) = SYS_PSELECT6_TIME64

func Select(nfd int, r *FdSet, w *FdSet, e *FdSet, timeout *Timeval) (n int, err error) {
	var ts *Timespec
	if timeout != nil {
		ts = &Timespec{Sec: int64(timeout.Sec), Nsec: int64(timeout.Usec) * 1000}
	}
	return pselect(nfd, r, w, e, ts, nil)
}

//sysnb	clockGettime(clock int, ts *Timespec) (err error) = SYS_CLOCK_GETTIME64
//sysnb	clockSettime(clock int, ts *Timespec) (err error) = SYS_CLOCK_SETTIME64
//sysnb	clockAdjtime(clock int, buf *Timex) (state int, err error) = SYS_CLOCK_ADJTIME64
//sys	clockNanosleep(clock int, flags int, time *Timespec, leftover *Timespec) (err error) = SYS_CLOCK_NANOSLEEP_TIME64

const _CLOCK_REALTIME = 0

func Gettimeofday(tv *Timeval) (err error) {
	var ts Timespec
	if err := clockGettime(_CLOCK_REALTIME, &ts); err != nil {
		return err
	}
	*tv = setTimeval(ts.Sec, ts.Nsec/1000)
	return nil
}

func Settimeofday(tv *Timeval) (err error) {
	ts := Timespec{Sec: int64(tv.Sec), Nsec: int64(tv.Usec) * 1000}
	return clockSettime(_CLOCK_REALTIME, &ts)
}

func Adjtimex(buf *Timex) (state int, err error) {
	return clockAdjtime(_CLOCK_REALTIME, buf)
}

func Nanosleep(time *Timespec, leftover *Timespec) (err error) {
	return clockNanosleep(_CLOCK_REALTIME, 0, time, leftover)
}

func setTimespec(sec, nsec int64) Timespec {
	return Timespec{Sec: sec, Nsec: nsec}
}

func setTimeval(sec, usec int64) Timeval {
	return Timeval{Sec: int32(sec), Usec: int32(usec)}
}

func timevalToTimespec(tv Timeval) Timespec {
	return Timespec{Sec: int64(tv.Sec), Nsec: int64(tv.Usec) * 1000}
}

func futimesat(dirfd int, path string, tv *[2]Timeval) (err error) {
	if tv == nil {
		return utimensat(dirfd, path, nil, 0)
	}
	ts := [2]Timespec{timevalToTimespec(tv[0]), timevalToTimespec(tv[1])}
	return utimensat(dirfd, path, &ts, 0)
}

func Time(t *Time_t) (Time_t, error) {
	var ts Timespec
	if err := clockGettime(_CLOCK_REALTIME, &ts); err != nil {
		return 0, err
	}
	if t != nil {
		*t = Time_t(ts.Sec)
	}
	return Time_t(ts.Sec), nil
}

func Utime(path string, buf *Utimbuf) error {
	if buf == nil {
		return utimensat(_AT_FDCWD, path, nil, 0)
	}
	ts := [2]Timespec{{Sec: buf.Actime}, {Sec: buf.Modtime}}
	return utimensat(_AT_FDCWD, path, &ts, 0)
}

func utimes(path string, tv *[2]Timeval) (err error) {
	return futimesat(_AT_FDCWD, path, tv)
}

// waitSiginfo is what waitid returns.
type waitSiginfo struct {
	Signo  int32
	Errno  int32
	Code   int32
	Pid    int32
	Uid    uint32
	Status int32
	_      [104]byte
}

//sys	waitid(idType int, id int, info *waitSiginfo, options int, rusage *Rusage) (err error)

// wait4 is waitid, because there is no system call wait4.
func wait4(pid int, wstatus *_C_int, options int, rusage *Rusage) (wpid int, err error) {
	const (
		_P_ALL  = 0
		_P_PID  = 1
		_P_PGID = 2

		_CLD_EXITED    = 1
		_CLD_KILLED    = 2
		_CLD_DUMPED    = 3
		_CLD_TRAPPED   = 4
		_CLD_STOPPED   = 5
		_CLD_CONTINUED = 6
	)
	idType, id := _P_PID, pid
	switch {
	case pid < -1:
		idType, id = _P_PGID, -pid
	case pid == -1:
		idType, id = _P_ALL, 0
	case pid == 0:
		idType = _P_PGID
	}
	var info waitSiginfo
	if err := waitid(idType, id, &info, options|WEXITED, rusage); err != nil {
		return -1, err
	}
	if info.Pid != 0 && wstatus != nil {
		s := info.Status
		switch info.Code {
		case _CLD_EXITED:
			s = s & 0xff << 8
		case _CLD_KILLED:
			s = s & 0x7f
		case _CLD_DUMPED:
			s = s&0x7f | 0x80
		case _CLD_TRAPPED, _CLD_STOPPED:
			// The upper bits can have a PTRACE_EVENT.
			s = s<<8 | 0x7f
		case _CLD_CONTINUED:
			s = 0xffff
		}
		*wstatus = _C_int(s)
	}
	return int(info.Pid), nil
}

func (r *PtraceRegs) PC() uint64 { return uint64(r.Pc) }

func (r *PtraceRegs) SetPC(pc uint64) { r.Pc = uint32(pc) }

func (iov *Iovec) SetLen(length int) {
	iov.Len = uint32(length)
}

func (msghdr *Msghdr) SetControllen(length int) {
	msghdr.Controllen = uint32(length)
}

func (cmsg *Cmsghdr) SetLen(length int) {
	cmsg.Len = uint32(length)
}

func InotifyInit() (fd int, err error) {
	return InotifyInit1(0)
}

//sys	ppoll(fds *pollFd, nfds int, timeout *Timespec, sigmask *sigset_t) (n int, err error) = SYS_PPOLL_TIME64

func Pause() error {
	_, err := ppoll(nil, 0, nil, nil)
	return err
}
