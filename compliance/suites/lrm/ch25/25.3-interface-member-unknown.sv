// lrm: 25.3
// expect: error
// kind: semantic
// error-line: 7
interface ifc; logic a; endinterface
module m (ifc i);
  initial i.nosuch = 1;
endmodule
module top; ifc i (); m u (i); endmodule
