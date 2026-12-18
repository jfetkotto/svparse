// lrm: 23.3.3.4
// expect: pass
interface ifc; logic a; endinterface
module sub (ifc i); endmodule
module top;
  ifc x ();
  sub u (x);
  sub w (.i(x));
endmodule
