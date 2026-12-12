// lrm: 25.3
// expect: error
// kind: semantic
// error-line: 6 7
interface ifc; logic a; endinterface
module m (ifc i); endmodule
module top; m u (); endmodule
