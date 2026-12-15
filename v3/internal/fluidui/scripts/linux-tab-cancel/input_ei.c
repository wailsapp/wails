// Input is restricted to the runner's disposable compositor, never the desktop.
#include <libei.h>
#include <poll.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

static struct ei_device *pointer, *keyboard;

static int dispatch(struct ei *ei) {
    ei_dispatch(ei);
    struct ei_event *event;
    while ((event = ei_get_event(ei))) {
        enum ei_event_type type = ei_event_get_type(event);
        if (type == EI_EVENT_DISCONNECT) {
            ei_event_unref(event);
            return -1;
        }
        if (type == EI_EVENT_SEAT_ADDED) {
            ei_seat_bind_capabilities(ei_event_get_seat(event),
                EI_DEVICE_CAP_POINTER_ABSOLUTE, EI_DEVICE_CAP_BUTTON,
                EI_DEVICE_CAP_KEYBOARD, NULL);
        }
        if (type == EI_EVENT_DEVICE_RESUMED || type == EI_EVENT_DEVICE_PAUSED || type == EI_EVENT_DEVICE_REMOVED) {
            struct ei_device *device = ei_event_get_device(event);
            fprintf(stderr, "EI_DEVICE event=%d keyboard=%d pointer=%d\n", type,
                ei_device_has_capability(device, EI_DEVICE_CAP_KEYBOARD),
                ei_device_has_capability(device, EI_DEVICE_CAP_POINTER_ABSOLUTE));
            if (type == EI_EVENT_DEVICE_RESUMED) {
                if (!pointer && ei_device_has_capability(device, EI_DEVICE_CAP_POINTER_ABSOLUTE) &&
                    ei_device_has_capability(device, EI_DEVICE_CAP_BUTTON)) {
                    pointer = ei_device_ref(device);
                    ei_device_start_emulating(pointer, 1);
                }
                if (!keyboard && ei_device_has_capability(device, EI_DEVICE_CAP_KEYBOARD)) {
                    keyboard = ei_device_ref(device);
                    ei_device_start_emulating(keyboard, 1);
                }
            }
        }
        ei_event_unref(event);
    }
    return 0;
}

int main(int argc, char **argv) {
    const char *runtime = getenv("XDG_RUNTIME_DIR");
    if (argc != 2 || !runtime || strncmp(runtime, "/tmp/fluidui-border-runtime.", 26) != 0) return 2;
    struct ei *ei = ei_new_sender(NULL);
    ei_configure_name(ei, "FluidUI isolated tab cancellation probe");
    if (ei_setup_backend_fd(ei, atoi(argv[1])) != 0) return 3;
    struct pollfd fd = {.fd = ei_get_fd(ei), .events = POLLIN};
    for (int i = 0; i < 100 && (!pointer || !keyboard); i++) {
        if (dispatch(ei) < 0) return 4;
        poll(&fd, 1, 50);
    }
    if (!pointer || !keyboard) {
        fprintf(stderr, "no keyboard/absolute pointer from private compositor\n");
        return 5;
    }
    puts("READY");
    fflush(stdout);
    char line[128], command;
    int x, y, result = 0;
    while (fgets(line, sizeof(line), stdin)) {
        if (dispatch(ei) < 0) { result = 6; break; }
        if (sscanf(line, " %c %d %d", &command, &x, &y) == 3 && command == 'M') {
            ei_device_pointer_motion_absolute(pointer, x, y);
        } else if (sscanf(line, " %c %d", &command, &x) == 2 && command == 'B') {
            ei_device_button_button(pointer, 272, x != 0);
        } else if (sscanf(line, " %c %d", &command, &x) == 2 && command == 'K') {
            ei_device_keyboard_key(keyboard, 1, x != 0); // Linux KEY_ESC
            ei_device_frame(keyboard, ei_now(ei));
        } else { result = 7; break; }
        ei_device_frame(pointer, ei_now(ei));
        ei_dispatch(ei);
        puts("OK");
        fflush(stdout);
    }
    ei_device_button_button(pointer, 272, false);
    ei_device_frame(pointer, ei_now(ei));
    ei_device_keyboard_key(keyboard, 1, false);
    ei_device_frame(keyboard, ei_now(ei));
    ei_dispatch(ei);
    ei_device_unref(keyboard);
    ei_device_unref(pointer);
    ei_unref(ei);
    return result;
}
