// lrm: 23.3.2.4
// expect: error
// kind: semantic
// error-line: 9
// .* is an implicit .name for every port; the only exception is that a port
// with a default value takes it. Port b has no default and no signal of its
// name, so its implicit .b is an error, as for .name (23.3.2.3).
module sub (input a, output b); endmodule
module top; logic a; sub u (.*); endmodule
