package transport

// Error parsing for SDK responses lives in pkg/jiekou (it owns the typed
// APIError). The transport calls Config.ErrorParser, supplied by the
// caller, to keep this package free of SDK-specific types.
