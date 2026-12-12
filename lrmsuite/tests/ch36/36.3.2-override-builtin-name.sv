// lrm: 36.3.2 36.3
// expect: pass
// A PLI application may override a built-in system task, so a call of one
// is written as usual.
module m;
  initial $display("may be served by a PLI override");
endmodule
