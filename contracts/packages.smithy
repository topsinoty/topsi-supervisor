$version: "2"

namespace os.packages

use os.types#Id
use os.types#Interrupted
use os.types#Manifest
use os.types#Outcome
use os.types#Reason
use os.types#Rejected

/// Optional package manager implemented as an ordinary module. Every operation is refused with DENIED for a caller its own authority policy does not allow (S04).
service Packages {
    version: "0.7.0"
    operations: [
        Install
        Allow
        Resume
        ListInstalled
        Describe
        Remove
    ]
    errors: [
        Rejected
        Interrupted
    ]
}

/// Read the artifact through Files when the address starts with a slash, and otherwise fetch it through Network with the address unchanged, which may be relative to the folder the system was served from. Keep it, and return its manifest name. An address installed before returns its name without fetching again. It takes the place of an installed module with the same name, which must be allowed again. Refused with INVALID for bytes that hold no manifest or whose manifest name holds a slash.
@idempotent
operation Install {
    input := {
        @required
        address: String
    }

    output := {
        @required
        module: Id
    }
}

/// Remember that the visitor approves what an installed module needs, and stage it with Kernel.Stage, granted exactly those needs, so Process.Spawn can start it. Refused with MISSING for a module that is not installed and INVALID when its kept bytes are damaged.
@idempotent
operation Allow {
    input := {
        @required
        module: Id
    }
}

/// Stage again, with Kernel.Stage, the first allowed module whose name follows the given one, and return its name, or nothing after the last. The reason says why it could not be made ready, and the outcome that this was interrupted. It approves nothing the visitor has not, so any linked caller may use it. The init calls it until nothing is returned.
@idempotent
operation Resume {
    input := {
        after: Id
    }

    output := {
        name: Id

        reason: Reason

        outcome: Outcome
    }
}

/// Return installed IDs in lexical order.
@readonly
operation ListInstalled {
    output := {
        @required
        modules: Names
    }
}

/// Read an installed manifest. Refused with MISSING for a module that is not installed and INVALID when its retained bytes are damaged.
@readonly
operation Describe {
    input := {
        @required
        module: Id
    }

    output := {
        @required
        manifest: Manifest
    }
}

/// Forget an installed module and Kernel.Unstage it. Processes of it already running keep running. Refused with MISSING for a module that is not installed.
operation Remove {
    input := {
        @required
        module: Id
    }
}

list Names {
    member: Id
}
