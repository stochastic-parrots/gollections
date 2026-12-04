// Package ring provides a generic fixed-capacity ring buffer for bounded
// histories and rolling aggregates. Inserting into a full ring returns the
// oldest value for the caller to account for. Callers manage time-based
// expiration and aggregate updates.
//
// Choose a ring for fixed-size sliding windows, recent histories, and rolling
// aggregates when insertion should evict the oldest value at capacity.
// [Ring.Overwrite] updates the newest value without changing the window order.
// For insertion and removal at both ends, use package
// [github.com/stochastic-parrots/gollections/deque].
//
// Construct an [ArrayRing] with [NewArray] before inserting values. The zero
// value has length and capacity zero. It supports queries, iteration,
// Overwrite, Truncate, and Clear, while Push panics. An initialized ring owns its
// storage. Pass it by pointer. Values are stored using Go assignment semantics.
//
// Oldest, Newest, and At inspect values in insertion order. Truncate keeps
// the most recently inserted values. IsFull reports Len() == Cap(), including
// for the zero value.
//
// All and Enumerate traverse from oldest to newest. Enumerate numbers values
// from zero. Iterators observe the ring when iteration begins. Callers must
// avoid mutation while iteration is running.
//
// ArrayRing marshals to a JSON array from oldest to newest. Formatting displays
// up to five values. Readonly views use the wrapped ring for formatting and JSON.
//
// Use [AsReadonly] to observe a ring through a live view. Callers must
// synchronize shared access when any goroutine may mutate the ring.
package ring
