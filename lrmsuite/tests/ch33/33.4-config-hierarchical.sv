// lrm: 33.4.2
// expect: pass
module top; sub u (); endmodule
module sub; endmodule
config inner; design sub; endconfig
config outer;
  design top;
  instance top.u use work.inner:config;
endconfig
