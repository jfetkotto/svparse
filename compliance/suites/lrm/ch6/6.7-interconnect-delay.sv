// lrm: 6.7
// expect: pass
// An interconnect net may carry a single delay value.
module m;
  interconnect #3 a;
  interconnect [1:0] #2.5 b, c;
endmodule
