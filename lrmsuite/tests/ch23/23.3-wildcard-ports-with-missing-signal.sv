// lrm: 23.3.2.4
// expect: error
// kind: semantic
// A port with no matching signal is an error under .* (LRM 23.3.2.4).
// has no default and tools warn.
module sub (input a, output b); endmodule
module top; logic a; sub u (.*); endmodule
