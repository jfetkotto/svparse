// lrm: 25.3
// expect: error
// kind: semantic
interface ifc; logic a; endinterface
module m (ifc i); endmodule
module top; m u (); endmodule
