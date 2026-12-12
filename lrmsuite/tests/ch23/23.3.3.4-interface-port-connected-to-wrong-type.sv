// lrm: 23.3.3.4
// expect: error
// kind: semantic
interface ifc; logic a; endinterface
module sub (ifc i); endmodule
module top;
  logic x;
  sub u (x);
endmodule
