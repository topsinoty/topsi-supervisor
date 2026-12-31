$version: "2"

namespace os.displaymanager

use os.types#Amount
use os.types#Id
use os.types#Interrupted
use os.types#Rejected

/// The required desktop role that arranges windows. Every change it accepts is committed and shown. Every operation but OpenDesktop is refused with CLOSED before the desktop is open and MISSING for an unknown key.
service DisplayManager {
    version: "0.6.0"
    operations: [
        OpenDesktop
        Open
        Place
        Minimize
        Focus
        Close
        Input
    ]
    errors: [
        Rejected
        Interrupted
    ]
}

/// Restore the session before the first frame, start the application of each window again in the window it had, as Process.Spawn does, and send shown to it. A window whose application is missing keeps what it held. Refused with DENIED for a caller that policy does not allow, which is any but init.
@idempotent
operation OpenDesktop {}

/// Start the application with this manifest name. Its window opens, focused on top, when it first calls Display. Refused as Process.Spawn is.
operation Open {
    input := {
        @required
        application: Id
    }
}

/// Move and resize a window.
@idempotent
operation Place {
    input := {
        @required
        key: Id

        @required
        x: Integer

        @required
        y: Integer

        @required
        width: Amount

        @required
        height: Amount
    }
}

/// Minimize or restore a window. A minimized window loses focus.
@idempotent
operation Minimize {
    input := {
        @required
        key: Id

        @required
        minimized: Boolean
    }
}

/// Raise a window to the top and focus it, restoring it if minimized.
@idempotent
operation Focus {
    input := {
        @required
        key: Id
    }
}

/// Close a window: send closed to its application, then stop its process with every process that process started.
operation Close {
    input := {
        @required
        key: Id
    }
}

/// Send the text of a window's field to its application and return without waiting for it. A window without a process has its application started again in it first. Refused as Display.Send is, and when the application must be started again, as Process.Spawn is.
operation Input {
    input := {
        @required
        key: Id

        @required
        text: String

        @required
        entered: Boolean
    }
}
