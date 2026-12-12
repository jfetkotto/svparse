// lrm: 10.3.2
// expect: pass
// Different bits of a variable may be driven by different assignments.
module m;
  logic [3:0] v;
  assign v[1:0] = 2'b01;
  assign v[3:2] = 2'b10;
endmodule
