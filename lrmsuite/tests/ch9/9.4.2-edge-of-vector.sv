// lrm: 9.4.2
// expect: pass
// posedge of a vector looks at its least significant bit.
module m;
  logic [3:0] v;
  initial @(posedge v);
endmodule
