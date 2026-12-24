// lrm: 6.24.1 22.5.1
// expect: pass
// A cast may have white space after its tick, and its bracket may come from the
// argument of the macro it is written in.
`define TOINT(x) int' x
module top;
  if (`TOINT((2.6)) != 3) $error("not a cast");
endmodule
