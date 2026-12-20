//go:build cef && !server && darwin

#include <dlfcn.h>
#include <unistd.h>

// The system call alone. It is not in a public header, so it can go away.
extern pid_t __fork(void) __attribute__((weak_import));

// fork replaces that of the system for the code that is linked into the
// application, which is how Go starts a program. Libraries keep their own.
//
// The fork of the system runs handlers in the new process. One of them frees
// memory, and Chromium has replaced the allocator. If a lock is held there, no
// thread is left to release it. The new process then waits for ever, and so do
// Go and every later start of a program.
//
// Go does not need the handlers: until it starts the program it only makes
// system calls.
pid_t fork(void) {
  if (&__fork != NULL) return __fork();
  pid_t (*system_fork)(void) = (pid_t(*)(void))dlsym(RTLD_NEXT, "fork");
  return system_fork();
}
