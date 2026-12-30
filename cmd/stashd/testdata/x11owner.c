// Owns the X11 clipboard with the text argv[1] for one second. With a second
// argument it also offers that target, the way password managers add their hint.
#include <X11/Xatom.h>
#include <X11/Xlib.h>
#include <string.h>
#include <unistd.h>

int main(int argc, char **argv) {
    Display *d = XOpenDisplay(NULL);
    if (!d || argc < 2) return 1;
    Window w = XCreateSimpleWindow(d, DefaultRootWindow(d), 0, 0, 1, 1, 0, 0, 0);
    Atom targets = XInternAtom(d, "TARGETS", False), utf8 = XInternAtom(d, "UTF8_STRING", False);
    Atom offer[3] = {targets, utf8, argc > 2 ? XInternAtom(d, argv[2], False) : None};
    XSetSelectionOwner(d, XInternAtom(d, "CLIPBOARD", False), w, CurrentTime);
    XFlush(d);
    for (int i = 0; i < 200; i++, usleep(5000)) {
        while (XPending(d)) {
            XEvent e;
            XNextEvent(d, &e);
            if (e.type != SelectionRequest) continue;
            XSelectionRequestEvent *q = &e.xselectionrequest;
            XEvent n = {0};
            n.xselection.type = SelectionNotify;
            n.xselection.requestor = q->requestor;
            n.xselection.selection = q->selection;
            n.xselection.target = q->target;
            n.xselection.time = q->time;
            n.xselection.property = q->property;
            if (q->target == targets)
                XChangeProperty(d, q->requestor, q->property, XA_ATOM, 32, PropModeReplace, (unsigned char *)offer, argc > 2 ? 3 : 2);
            else if (q->target == utf8)
                XChangeProperty(d, q->requestor, q->property, utf8, 8, PropModeReplace, (unsigned char *)argv[1], strlen(argv[1]));
            else
                n.xselection.property = None;
            XSendEvent(d, q->requestor, False, 0, &n);
            XFlush(d);
        }
    }
    return 0;
}
