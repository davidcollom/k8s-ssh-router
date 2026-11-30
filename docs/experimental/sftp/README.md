# Experimental SFTP reference

SFTP is not available in the application. The SSH request handler rejects subsystem requests; shell and command execution retain their existing behavior.

These three `.go.txt` files preserve the unfinished prototype and its unused test helpers. They are reference material, not a buildable Go package. The helpers never exercised the production SSH dispatch path.

The prototype does not implement the current `pkg/sftp` request-handler interfaces. Directory listing is unfinished, writes do not honor offsets or deliver buffered input to the pod, and remote shell commands do not quote file paths. It must not be enabled as a working SFTP backend.

A future implementation needs a defined pod-scoped filesystem contract, safe path and symlink handling, complete read/write/list/stat/rename/remove/attribute semantics, and tests that verify the authenticated pod selection and remote operations. It must not fall back to the router host's filesystem.
