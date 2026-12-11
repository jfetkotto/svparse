// lrm: 25.3.3
// expect: pass
interface ifc; logic a; endinterface
module m (interface i);
  initial i.a = 1;
endmodule
module top; ifc i (); m u (i); endmodule
